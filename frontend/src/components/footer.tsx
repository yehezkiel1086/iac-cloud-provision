export function Footer() {
  return (
    <footer className="border-t bg-muted/30">
      <div className="container mx-auto flex flex-col items-center justify-between gap-2 px-4 py-6 text-sm text-muted-foreground sm:flex-row">
        <p>JobBoard DevOps Portfolio Project</p>
        <p>Provisioned with OpenTofu, Ansible, Go &amp; Next.js</p>
      </div>
    </footer>
  );
}
