// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This file is intended to be imported as an ES module.
// In JS:
//   import PrpcClient from "path/to/prpc-client.js";
// In HTML:
//   <script type="module" src="path/to/prpc-client.js">

/**
 * PrpcClient
 *
 * Provides a pRPC API client.
 * Protocol: https://godoc.org/go.chromium.org/luci/grpc/prpc
 */
export default class PrpcClient {

  /**
   * Args:
   *   host (String): pRPC server host, defaults to current document host.
   *   accessToken (String): OAuth 2.0 access token to use in RPC.
   *   insecure (Boolean, default false): If true, use HTTP instead of HTTPS.
   */
  constructor(host=document.location.host, accessToken=null, insecure=false) {
    this.host = host;
    this.accessToken = accessToken;
    this.insecure = insecure;
  }

  /**
   * Send an RPC request.
   * @return {!Promise}
   *
   * Args:
   *   service (String): Full service name, including package name.
   *   method (String): Service method name.
   *   message (Object): The pRPC message to send.
   *
   * Returns:
   *   A Promise, resolved if the pRPC request returns with status OK or
   *   rejected with an RPCError otherwise.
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

    return new Promise((resolve, reject) => {
      try {
        resolve(this._sendCall(service, method, message));
      } catch (err) {
        reject(err);
      }
    });
  }

  async _sendCall(service, method, message) {
    if (!service) {
      throw new Error('missing required argument: service');
    }
    if (!method) {
      throw new Error('missing required argument: method');
    }
    if (!message) {
      throw new Error('missing required argument: message');
    }

    const url = `${this._protocol()}//${this.host}/prpc/${service}/${method}`;
    const options = this._requestOptions(message);

    let response;
    try {
      response = await fetch(url, options);
    } catch (err) {
      throw new HttpError(response.status, `fetch error: ${err}`);
    }

    if (!response.headers.hasOwnProperty('X-Prpc-Grpc-Code')) {
      throw new HttpError(response.status,
          'Invalid response: no X-Prpc-Grpc-Code response header');
    }

    let rpcCode;
    try {
      rpcCode = new RPCCode(response.headers['X-Prpc-Grpc-Code']);
    } catch (err) {
      throw new HttpError(response.status,
          `Invalid X-Prpc-Grpc-Code response header: ${err}`);
    }

    let responseObj;
    try {
      responseObj = await response.json();
    } catch (err) {
      throw new Error(`could not parse response: ${err}`);
    }

    if (rpcCode.code !== rpcCode.codeNames.OK) {
      throw new GrpcError(code, responseObj);
    }

    return responseObj;
  }

  /**
   * Returns response code name or undefined.
   */
  codeName(code) {
    return this.codeNames[code];
  }

  _protocol() {
    if (this.insecure === true) {
      return 'http:';
    } else if (this.insecure === null && this.host === document.location.host) {
      return document.location.protocol;
    } else {
      return 'https:';
    }
  }

  _requestOptions(message) {
    let headers = {
      'content-type': 'application/json',
    };
    if (this.accessToken) {
      headers['authorization'] = `Bearer ${this.accessToken}`;
    }

    return {
      method: 'POST',
      headers: headers,
      body: JSON.stringify(message),
    };
  }

}

/**
 * Represents a code from a gRPC response.
 * Reference: https://github.com/grpc/grpc-go/blob/972dbd2/codes/codes.go#L43
 */
export class RPCCode {

  constructor(code) {
    if (typeof code === 'undefined') {
      throw new Error('missing required argument: code');
    }

    code = parseInt(code, 10);
    if (isNaN(code)) {
      throw new Error('pRPC-gRPC code must be a number, got: ' + code);
    }

    this.code = code;

    // Set this.codeName.
    for (let name of Object.keys(this.codeNames)) {
      if (this.codeNames[name] === this.code) {
        this.codeName = name;
      }
    }

    if (!this.codeName) {
      throw new Error('got a pRPC-gRPC code that does not exist: ' + code);
    }
  }

  toString() {
    return this.codeName;
  }

  valueOf() {
    return this.code;
  }

  get codeNames() {
    return {
      OK: 0,
      CANCELED: 1,
      UNKNOWN: 2,
      INVALID_ARGUMENT: 3,
      DEADLINE_EXCEEDED: 4,
      NOT_FOUND: 5,
      ALREADY_EXISTS: 6,
      PERMISSION_DENIED: 7,
      UNAUTHENTICATED: 16,
      RESOURCE_EXHAUSTED: 8,
      FAILED_PRECONDITION: 9,
      ABORTED: 10,
      OUT_OF_RANGE: 11,
      UNIMPLEMENTED: 12,
      INTERNAL: 13,
      UNAVAILABLE: 14,
      DATA_LOSS: 15,
    };
  }
}

/**
 * Data class representing an error returned from pRPC-gRPC.
 */
export class GrpcError extends Error {
  constructor(code, description) {
    super();
    if (code === null) {
      throw new Error('missing required argument: code');
    }

    this.name = 'GrpcError';
    this.code = code;
    this.description = description;
    this.message = 'code = ' + code + ' desc = ' + description;
  }
}

/**
 * Data class representing a 400 or 500 HTTP status.
 */
export class HttpError extends Error {
  constructor(status, description) {
    super();
    if (status === null) {
      throw new Error('missing required argument: status');
    }

    this.name = 'HttpError';
    this.status = status;
    this.description = description;
    this.message = 'status = ' + status + ' desc = ' + description;
  }
}
