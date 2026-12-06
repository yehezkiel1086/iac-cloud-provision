module.exports = {
  apps: [
    {
      name: "jobboard-frontend",
      script: ".next/standalone/server.js",
      exec_mode: "fork",
      instances: 1,
      env: {
        NODE_ENV: "production",
        PORT: 3000,
        HOSTNAME: "127.0.0.1",
      },
    },
  ],
};
