// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This file is intended to be imported as an ES module.
// In JS:
//   import ChopsPrpcClient from "path/to/chops-prpc-client.js";
// In HTML:
//   <script type="module" src="path/to/chops-prpc-client.js">

/**
 * ChopsPrpcClient
 *
 * Provides a pRPC API client.
 * Protocol: https://godoc.org/go.chromium.org/luci/grpc/prpc
 */
export default class ChopsPrpcClient {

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

    this.codeNames = {};
    for (let name of Object.keys(RPCCodes)) {
      this.codeNames[RPCCodes[name]] = name;
    }
  }

  /**
   * Send an RPC request.
   * @return {!Promise}
   *
   * Args:
   *   service (String): Full service name, including package name.
   *   method (String): Service method name.
   *
   * Returns:
   *   A Promise, resolved if the pRPC request returns with status OK or
   *   rejected with an RPCError otherwise.
   */
  call(service, method) {
    if (!service) {
      throw new Error('missing required argument: service');
    }
    if (!method) {
      throw new Error('missing required argument: method');
    }

    return new Promise((resolve, reject) => {
      try {
        const responseText = this._sendCall(service, method);
        resolve(responseText);
      } catch (err) {
        if (err instanceof RPCError) {
          reject(err);
        } else {
          throw err;
        }
      }
    });
  }

  async _sendCall(service, method) {
    if (!service) {
      throw new Error('missing required argument: service');
    }
    if (!method) {
      throw new Error('missing required argument: method');
    }

    const url = `${this._protocol()}//${this.host}/prpc/${service}/${method}`;
    const options = this._requestOptions();
    const response = await fetch(url, options);
    if (!response.headers.hasOwnProperty('X-Prpc-Grpc-Code')) {
      throw new HttpError(response.status,
          'Invalid response: no X-Prpc-Grpc-Code response header');
    }

    const codeHeader = response.headers['X-Prpc-Grpc-Code'];
    let code;
    try {
      code = parseInt(codeHeader, 10);
      if (isNaN(code)) {
        throw new Error('pRPC-gRPC code is not defined');
      }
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

  _requestOptions() {
    let headers = {
      'content-type': 'application/json',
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
export const RPCCodes = {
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
  DATA_LOSS: 15
};


export class RPCError extends Error {
  constructor(code=null, description) {
    super();
    if (code === null) {
      throw new Error('code is not set');
    }
    this.code = code;
    this.description = description;
    this.message = 'code = ' + code + ' desc = ' + description;
  }
}

export class GrpcError extends RPCError {
  constructor(code, description) {
    super(code, description);
    this.name = 'GrpcError';
  }
}

export class HttpError extends RPCError {
  constructor(code, description) {
    super(code, description);
    this.name = 'HttpError';
  }
}
