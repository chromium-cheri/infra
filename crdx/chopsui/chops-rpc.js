// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * ChopsPrpcClient
 *
 * Provides a pRPC API client.
 * Protocol: https://godoc.org/go.chromium.org/luci/grpc/prpc
 */
class ChopsPrpcClient {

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

    // TODO(CL): Test these
    if (!host) {
      throw Error('no host');
    }
    if (!service) {
      throw Error('no service');
    }
    if (!method) {
      throw Error('no method');
    }

    this.codeNames = {};
    for (let name of RPCCodes) {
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
   *  A Promise, respolved when the pRPC request returns or fails.
   */
  call(service, method) {
    // TODO(CL): Validate args exist
    const url = `${this._protocol()}//${this.host}/prpc/${service}/${method}`;

    return new Promise((reject, resolve) => {
      try {
        const prpcStatus = this.sendCall():
        resolve(prpcStatus);
      } catch (err) {
        reject(err);
      }
    });

  sendCall() {
    const options = this._requestOptions();
    const response = await fetch(url, options);

    const codeHeader = response.headers['X-Prpc-Grpc-Code'];
    if (!codeHeader) {
      throw new HttpError(response.status,
          'Invalid response: no X-Prpc-Grpc-Code response header');
    }

    try {
      const code = parseInt(codeHeader, 10);
      if (code === null || isNaN(code)) {
        throw new Error('pRPC-gRPC code is not defined');
      }
    } catch (e) {
      throw new HttpError(response.status,
          `Invalid X-Prpc-Grpc-Code response header "${codeHeader}": ${e}`);
    }

    try {
      const responseText = await response.text();
    } catch {
      throw new Error('could not parse response');
    }

    if (code !== RPCCodes.OK) {
      throw new GrpcError(code, responseText);
    }

    // TODO(CL): Get message... or is message the proto message?
    // TODO(CL): Get details... is details the messages?
    return new PrpcStatus(code, message, details);
  }

  /**
   * Returns response code name or undefined.
   */
  codeName(code) {
    return this.codeNames[code];
  };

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
const RPCCodes = {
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


class RPCError extends Error {
  constructor(code, description) {
    super();
    if (code == null) {
      throw new Error('code is not set');
    }
    this.code = code;
    this.description = description;
    this.message = 'code = ' + code + ' desc = ' + description;
  }
}

class GrpcError extends RPCError {
  constructor(code, description) {
    super(code, description);
    this.name = 'GrpcError';
  }
}

class HttpError extends RPCError {
  constructor(code, description) {
    super(code, description);
    this.name = 'HttpError';
  }
}

class PrpcStatus {
  constructor(code, message, details) {
  }
}
