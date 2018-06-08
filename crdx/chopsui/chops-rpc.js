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
  }

  /**
   * Send an RPC request.
   * @return {!ChopsRpcCall}
   *
   * Args:
   *   service (String): Full service name, including package name.
   *   method (String): Service method name.
   *
   * Returns:
   *  A Promise, respolved when the pRPC request returns or fails.
   */
  call(service, method) {
    return new ChopsRpcCall(this.host, service, method,
        this.accessToken, this.insecure)
  }

}

/**
 * ChopsRpcCall
 *
 * Represents a single RPC call.
 * Protocol: https://godoc.org/go.chromium.org/luci/grpc/prpc
 */
class ChopsRpcCall {

  /**
   * Args:
   *   host (String): pRPC server host, defaults to current document host.
   *   service (String): Full service name, including package name.
   *   method (String): Service method name.
   *   timeout (Number): Request timeout in milliseconds. Defaults to 0 (no timeout).
   *   accessToken (String): OAuth 2.0 access token to use in RPC.
   *   insecure (Boolean, default false): If true, use HTTP instead of HTTPS.
   */
  constructor(host, service, method, accessToken, insecure=false) {
    this.codeNames = {};
    for (let name of RPCCodes) {
      this.codeNames[RPCCodes[name]] = name;
    }

    return Promise();
  }

  /**
   * Returns response code name or undefined.
   */
  codeName(code) {
    return this.codeNames[code];
  };

  _generateUrl() {
    var insecure = this.insecure;
    var host = this.host;
    var service = this.service;
    var method = this.method;

    if (!host) {
      throw Error('no host');
    }
    if (!service) {
      throw Error('no service');
    }
    if (!method) {
      throw Error('no method');
    }

    if (!host || !service || !method) {
      return '';
    }

    var protocol = 'https:';
    if (insecure === true) {
      protocol = 'http:';
    } else if (insecure == null && host === document.location.host) {
      protocol = document.location.protocol;
    }

    return protocol + '//' + host + '/prpc/' + service + '/' + method;
  }

  toRequestOptions() {
    var headers = {};
    if (this.request != null) {
      headers['content-type'] = 'application/json'
    }
    if (this.timeout) {
      headers['x-prpc-timeout'] = this.timeout + 'm';
    }
    if (this.accessToken) {
      headers['authorization'] = 'Bearer ' + this.accessToken;
    }

    return {
      url: this._generateUrl(),
      method: 'POST',
      headers: headers,
      body: this.request,
      handleAs: 'json',
      jsonPrefix: ')]}\'',
      timeout: this.timeout
    };
  }

  send(options) {
    if (this.xhr) {
      throw Error('Already sent');
    }

    this._setInsecure(options.insecure);
    this._setHost(options.host);
    this._setService(options.service);
    this._setMethod(options.method);
    this._setRequest(options.request);
    this._setTimeout(options.timeout);
    this._setAccessToken(options.accessToken);

    // TODO(CL): Use fetch instead of iron-request
    this._ironRequest = document.createElement('iron-request');
    this._ironRequest.send(this.toRequestOptions());
    this.xhr = this._ironRequest.xhr;
    this._ironRequest.completes
      .then(this._done.bind(this, null))
      .catch(this._done.bind(this));
  }

  abort() {
    if (this.xhr) {
      // This will cause a 'Request aborted' error to be sent via reject.
      this.xhr.abort();
    }
  }

  _done(error) {
    try {
      var status = this.xhr.status;
      if (error && typeof status !== 'number') {
        // We didn't receive the response.
        throw error;
      }

      var codeHeader = this.xhr.getResponseHeader('X-Prpc-Grpc-Code');
      if (!codeHeader) {
        throw new rpc.HttpError( status,
            'Invalid response: no X-Prpc-Grpc-Code response header');
      }

      try {
        this._setCode(parseInt(codeHeader, 10));
        if (this.code == null || isNaN(this.code)) {
          throw Error('code is not defined');
        }
      } catch (e) {
        throw new rpc.HttpError( status,
            'Invalid X-Prpc-Grpc-Code response header "' + codeHeader +
            '": ' + e
        );
      }

      if (this.code !== rpc.Code.OK) {
        throw new rpc.GrpcError(this.code, this.xhr.responseText);
      }

      if (this._ironRequest.response == null) {
        throw Error('could not parse response');
      }

      this._setResponse(this._ironRequest.response);
      this._setError(null);
      this._resolveCompletes(this);
    } catch (e) {
      this._setResponse(null);
      this._setError(e);
      this._rejectCompletes(e);
    }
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
