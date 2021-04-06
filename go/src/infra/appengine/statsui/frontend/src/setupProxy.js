/* eslint-disable */
const { createProxyMiddleware } = require('http-proxy-middleware');

// Proxy all /api methods
module.exports = function (app) {
  app.use(
    '/prpc',
    createProxyMiddleware({
      target: 'http://localhost:8800',
      changeOrigin: true,
    })
  );
};
