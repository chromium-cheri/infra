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
   *   service (String): Full service name, including package name.
   *   host (String): pRPC server host, defaults to current document host.
   *   accessToken (String): OAuth 2.0 access token to use in RPC.
   *   insecure (Boolean, default false): If true, use HTTP instead of HTTPS.
   */
  constructor(service, host=document.location.host, accessToken=null, insecure=false) {
    if (!service) {
      throw new Error('missing required argument: service');
    }

    this.service = service;
    this.host = host;
    this.accessToken = accessToken;
    this.insecure = insecure;
  }

  /**
   * Send an RPC request.
   * @return {!Promise}
   *
   * Args:
   *   method (String): Service method name.
   *   message (Object): The pRPC message to send.
   *
   * Returns:
   *   A Promise, resolved if the pRPC request returns with status OK or
   *   rejected with an RPCError otherwise.
   */
  call(method, message) {
    if (!method) {
      throw new Error('missing required argument: method');
    }

    return new Promise((resolve, reject) => {
      try {
        const responseText = this._sendCall( method, message);
        resolve(responseText);
      } catch (err) {
        reject(err);
      }
    });
  }

  async _sendCall(method, message) {
    if (!method) {
      throw new Error('missing required argument: method');
    }

    const url = `${this._protocol()}//${this.host}/prpc/${this.service}/${method}`;
    const options = this._requestOptions(message);
    const response = await fetch(url, options);
    if (!response.headers.hasOwnProperty('X-Prpc-Grpc-Code')) {
      throw new HttpError(response.status,
          'Invalid response: no X-Prpc-Grpc-Code response header');
    }

    let rpcCode;
    try {
      rpcCode = RPCCode(response.headers['X-Prpc-Grpc-Code']);
    } catch (err) {
      throw new HttpError(response.status,
          `Invalid X-Prpc-Grpc-Code response header "${codeHeader}": ${err}`);
    }

    let responseText;
    try {
      responseText = await response.text();
    } catch {
      throw new Error('could not parse response');
    }

    if (code !== RPCCodes.OK) {
      throw new GrpcError(code, responseText);
    }

    return responseText;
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
      body: JSON.stringify(message),
    };
    if (this.accessToken) {
      headers['authorization'] = `Bearer ${this.accessToken}`;
    }

    return {
      method: 'POST',
      headers: headers,
    };
  }

}

/**
 * gRPC response codes.
 * based on https://github.com/grpc/grpc-go/blob/972dbd2/codes/codes.go#L43
 * @enum {number}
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

    if (!this.codeNames.hasOwnProperty(code)) {
      throw new Error('got a pRPC-gRPC code that does not exist: ' + code);
    }

    this.code = code;

    // Set this.codeName.
    for (let name of Object.keys(this.codeNames)) {
      if (this.codeNames[name] === this.code) {
        this.codeName = name;
      }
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

export class HttpError extends Error {
  constructor(code, description) {
    super();
    if (status === null) {
      throw new Error('missing required argument: status');
    }

    this.name = 'HttpError';
    this.code = code;
    this.description = description;
    this.message = 'code = ' + code + ' desc = ' + description;
  }
}
