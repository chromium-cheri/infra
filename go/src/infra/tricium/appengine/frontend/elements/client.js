/**
 * A simple client for sending JSON pRPC to the server.
 */

'use strict';

/**
 * Send a request for feedback stats for a particular analyzer.
 *
 * @param {Date} start
 * @param {Date} end
 *
 * @return {Promise} Resolves if successful, or rejects with error.
 */
async function feedback(categoryName) {
  const request = {
    category: categoryName,
  };
  const response = await _rpcRequest('tricium.Tricium', 'Feedback', request);
  if (_isOk(response)) {
    return await _parseRpcJson(response);
  }
  throw Error(await _message(response));
}

/** Checks if the response indicates an OK response. */
function _isOk(response) {
  return _rpcCode(response) == 0 && response.status == 200;
}

/** @return {number} The RPC code from the response, NaN if absent. */
function _rpcCode(response) {
  return parseInt(response.headers.get('X-Prpc-Grpc-Code'), 10);
}

/** @return {Promise} Resolves to parsed object. */
async function _parseRpcJson(response) {
  const jsonPrefix = ')]}\'';
  const text = await response.text();
  return JSON.parse(text.substring(jsonPrefix.length));
}

/** @return {Promise} Resolves to a description of an RPC response. */
async function _message(response) {
  const code = _rpcCode(response);
  const text = await response.text();
  return `X-Prpc-Grpc-Code: ${code}\n` +
      `HTTP status: ${response.status}\n` +
      `Body: ${text}`;
}

/**
 * Make a pRPC request with JSON data to the given service.
 *
 * For more about pRPC, see:
 *   https://godoc.org/github.com/luci/luci-go/grpc/prpc
 *
 * This is partly copied from the tricium-client element in
 * https://chromium.googlesource.com/infra/gerrit-plugins/tricium.
 *
 * : This could be changed to use the rpc-client element from
 * https://chromium.googlesource.com/infra/luci/luci-go/+/master/web/inc/rpc/.
 *
 * @param {string} service Service name, including package name.
 * @param {string} method The RPC method name.
 * @param {Object} request Request message object.
 * @return {Promise} Resolves to a fetch Response object.
 */
async function _rpcRequest(service, method, request) {
  const url = `/prpc/${service}/${method}`;
  const headers = new Headers({
    'Content-Type': 'application/json',
    'Accept': 'application/json',
  });
  const opts = {
    headers,
    method: 'POST',
    body: JSON.stringify(request),
  };
  return await fetch(url, opts);
}
