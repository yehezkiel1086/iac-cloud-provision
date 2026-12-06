package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

type memJobRepo struct {
	jobs        map[uuid.UUID]domain.Job
	attachments map[uuid.UUID][]domain.Attachment
	listCalls   int
}

func newMemJobRepo() *memJobRepo {
	return &memJobRepo{
		jobs:        make(map[uuid.UUID]domain.Job),
		attachments: make(map[uuid.UUID][]domain.Attachment),
	}
}

func (r *memJobRepo) Create(_ context.Context, job *domain.Job) error {
	r.jobs[job.ID] = *job
	return nil
}

func (r *memJobRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Job, error) {
	j, ok := r.jobs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &j, nil
}

func (r *memJobRepo) List(_ context.Context, filter domain.JobFilter) ([]domain.Job, int, error) {
	r.listCalls++
	var out []domain.Job
	for _, j := range r.jobs {
		if filter.PublishedOnly && !j.IsPublished {
			continue
		}
		out = append(out, j)
	}
	return out, len(out), nil
}

func (r *memJobRepo) Update(_ context.Context, job *domain.Job) error {
	r.jobs[job.ID] = *job
	return nil
}

func (r *memJobRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.jobs, id)
	return nil
}

func (r *memJobRepo) AddAttachment(_ context.Context, att *domain.Attachment) error {
	r.attachments[att.JobID] = append(r.attachments[att.JobID], *att)
	return nil
}

func (r *memJobRepo) ListAttachments(_ context.Context, jobID uuid.UUID) ([]domain.Attachment, error) {
	return r.attachments[jobID], nil
}

func (r *memJobRepo) GetAttachmentByID(_ context.Context, id uuid.UUID) (*domain.Attachment, error) {
	for _, list := range r.attachments {
		for _, a := range list {
			if a.ID == id {
				cp := a
				return &cp, nil
			}
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memJobRepo) DeleteAttachment(_ context.Context, _ uuid.UUID) error {
	return nil
}

type memCache struct {
	store   map[string][]byte
	failErr error
}

func newMemCache() *memCache {
	return &memCache{store: make(map[string][]byte)}
}

func (c *memCache) Get(_ context.Context, key string) ([]byte, error) {
	if c.failErr != nil {
		return nil, c.failErr
	}
	v, ok := c.store[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return v, nil
}

func (c *memCache) Set(_ context.Context, key string, val []byte, _ time.Duration) error {
	if c.failErr != nil {
		return c.failErr
	}
	c.store[key] = val
	return nil
}

func (c *memCache) Delete(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(c.store, k)
	}
	return nil
}

func (c *memCache) DeleteByPrefix(_ context.Context, prefix string) error {
	for k := range c.store {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.store, k)
		}
	}
	return c.failErr
}

func (c *memCache) Ping(_ context.Context) error { return c.failErr }

func TestJobUsecase_ListAndCache(t *testing.T) {
	repo := newMemJobRepo()
	pubID := uuid.New()
	unpubID := uuid.New()
	repo.jobs[pubID] = domain.Job{ID: pubID, Title: "Go Engineer", IsPublished: true}
	repo.jobs[unpubID] = domain.Job{ID: unpubID, Title: "Draft Role", IsPublished: false}

	cache := newMemCache()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	uc := NewJobUsecase(repo, cache, logger)

	res1, err := uc.List(context.Background(), domain.JobFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, res1.Total)
	assert.Equal(t, 1, repo.listCalls)

	// Second call hits cache without calling repo again.
	res2, err := uc.List(context.Background(), domain.JobFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, res2.Total)
	assert.Equal(t, 1, repo.listCalls)

	// Redis down degrades gracefully to DB.
	cache.failErr = errors.New("redis connection refused")
	res3, err := uc.List(context.Background(), domain.JobFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, res3.Total)
	assert.Equal(t, 2, repo.listCalls)
}

func TestJobUsecase_Get(t *testing.T) {
	repo := newMemJobRepo()
	pubID := uuid.New()
	unpubID := uuid.New()
	repo.jobs[pubID] = domain.Job{ID: pubID, Title: "SRE", IsPublished: true}
	repo.jobs[unpubID] = domain.Job{ID: unpubID, Title: "Hidden", IsPublished: false}
	repo.attachments[pubID] = []domain.Attachment{{ID: uuid.New(), JobID: pubID, FileName: "jd.pdf"}}

	uc := NewJobUsecase(repo, newMemCache(), nil)

	detail, err := uc.Get(context.Background(), pubID)
	require.NoError(t, err)
	assert.Equal(t, "SRE", detail.Job.Title)
	assert.Len(t, detail.Attachments, 1)

	_, err = uc.Get(context.Background(), unpubID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	_, err = uc.Get(context.Background(), uuid.New())
	require.ErrorIs(t, err, domain.ErrNotFound)
}
