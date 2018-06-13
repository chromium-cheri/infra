// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

(function(window) {

  /**
   * Class for interacting with a pRPC API.
   * Protocol: https://godoc.org/go.chromium.org/luci/grpc/prpc
   */
  class PrpcClient {

    /**
     * @constructor
     * @param host {string} pRPC server host, defaults to current document host.
     * @param accessToken {string} OAuth 2.0 access token to use in RPC.
     * @param insecure {boolean} If true, use HTTP instead of HTTPS.
     */
    constructor(host=document.location.host, accessToken=null, insecure=false) {
      this.host = host;
      this.accessToken = accessToken;
      this.insecure = insecure;
    }

    /**
     * Send an RPC request.
     * @param service {string} Full service name, including package name.
     * @param method {string} Service method name.
     * @param message {object} The pRPC message to send.
     * @return {Promise} A Promise, resolved if the pRPC request returns with
     *   status OK or rejected with an RPCError otherwise.
     */
    call(service, method, message) {
      if (!service) {
        throw new Error('missing required argument: service');
      }
      if (!method) {
        throw new Error('missing required argument: method');
      }
      if (!message) {
        throw new Error('missing required argument: message');
      }

      return new Promise(async (resolve, reject) => {
        try {
          const url = `${this._protocol()}//${this.host}/prpc/${service}/${method}`;
          const options = this._requestOptions(message);

          let response;
          try {
            response = await fetch(url, options);
          } catch (err) {
            throw new ProtocolError(response.status, `fetch error: ${err}`);
          }

          if (!response.headers.hasOwnProperty('X-Prpc-Grpc-Code')) {
            throw new ProtocolError(response.status,
                'Invalid response: no X-Prpc-Grpc-Code response header');
          }

          let rpcCode;
          try {
            rpcCode = this._parseRPCCode(response.headers['X-Prpc-Grpc-Code']);
          } catch (err) {
            throw new ProtocolError(response.status,
                `Invalid X-Prpc-Grpc-Code response header: ${err}`);
          }

          const responseObj = await response.json();

          if (String(rpcCode) !== 'OK') {
            throw new GrpcError(rpcCode, responseObj);
          }

          resolve(responseObj);
        } catch (err) {
          reject(err);
        }
      });
    }

    /**
     * @return {string} either http or https, depending on options.
     */
    _protocol() {
      if (this.insecure === true) {
        return 'http:';
      } else {
        return 'https:';
      }
    }

    /**
     * @return {object} the options used in fetch().
     */
    _requestOptions(message) {
      const headers = {
        'accept': 'application/json',
        'content-type': 'application/json',
      };
      if (this.accessToken) {
        headers.authorization = `Bearer ${this.accessToken}`;
      }

      return {
        method: 'POST',
        headers: headers,
        body: JSON.stringify(message),
      };
    }

    /**
     * @param {number|string} the gRPC code number.
     * @return {object|null} the code and label for the gRPC code, or null.
     */
    _parseRPCCode(rpcCode) {
      if (typeof rpcCode === 'undefined') {
        throw new Error('missing required argument: rpcCode');
      }

      rpcCode = Number.parseInt(rpcCode, 10);
      if (Number.isNaN(rpcCode)) {
        throw new Error('pRPC-gRPC code must be a number, got: ' + rpcCode);
      }

      if (!this.rpcCodesToNames.hasOwnProperty(rpcCode)) {
        throw new Error('got a pRPC-gRPC code that does not exist: ' + rpcCode);
      }

      return this.rpcCodesToNames[rpcCode];
    }

    /**
     * Reference: https://github.com/grpc/grpc-go/blob/972dbd2/codes/codes.go#L43
     * @return {object} where the key is the gRPC code and the value is the string label.
     */
    get rpcCodesToNames() {
      return {
        0: 'OK',
        1: 'CANCELED',
        2: 'UNKNOWN',
        3: 'INVALID_ARGUMENT',
        4: 'DEADLINE_EXCEEDED',
        5: 'NOT_FOUND',
        6: 'ALREADY_EXISTS',
        7: 'PERMISSION_DENIED',
        8: 'RESOURCE_EXHAUSTED',
        9: 'FAILED_PRECONDITION',
        10: 'ABORTED',
        11: 'OUT_OF_RANGE',
        12: 'UNIMPLEMENTED',
        13: 'INTERNAL',
        14: 'UNAVAILABLE',
        15: 'DATA_LOSS',
        16: 'UNAUTHENTICATED',
      };
    }
  }

  /**
   * Data class representing an error returned from pRPC-gRPC.
   */
  class GrpcError extends Error {
    constructor(code, description) {
      super();
      if (code === null) {
        throw new Error('missing required argument: code');
      }

      this.code = code;
      this.description = description;
      this.message = 'code = ' + code + ' desc = ' + description;
    }
  }

  /**
   * Data class representing a 400 or 500 HTTP status.
   */
  class ProtocolError extends Error {
    constructor(httpStatus, description) {
      super();
      if (httpStatus === null) {
        throw new Error('missing required argument: status');
      }

      this.httpStatus = httpStatus;
      this.description = description;
      this.message = 'status = ' + httpStatus + ' desc = ' + description;
    }
  }

  // Export variables onto window.chops.rpc.
  window.chops = window.chops || {};
  window.chops.rpc = window.chops.rpc || {};
  window.chops.rpc.PrpcClient = PrpcClient;
  window.chops.rpc.ProtocolError = ProtocolError;
  window.chops.rpc.GrpcError = GrpcError;
})(window);
