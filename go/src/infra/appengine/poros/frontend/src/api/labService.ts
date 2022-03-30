// Copyright 202 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Empty } from './common/empty';
import { FieldMask } from './common/field_mask';
import { rpcClient } from './common/RpcClient';
import { fromJsonTimestamp, isSet } from './common/utils';

/** Performs operations on Labs. */
export interface ILabService {
  /** Creates the given Lab. */
  create(request: CreateLabRequest): Promise<LabEntity>;
  /** Retrieves a Lab for a given unique value. */
  get(request: GetLabRequest): Promise<LabEntity>;
  /** Update a single lab in EnterpriseLab. */
  update(request: UpdateLabRequest): Promise<LabEntity>;
  /** Deletes the given Lab. */
  delete(request: DeleteLabRequest): Promise<Empty>;
  /** Lists all Labs. */
  list(request: ListLabsRequest): Promise<ListLabsResponse>;
}

export class LabService implements ILabService {
  constructor() {
    this.create = this.create.bind(this);
    this.get = this.get.bind(this);
    this.update = this.update.bind(this);
    this.delete = this.delete.bind(this);
    this.list = this.list.bind(this);
  }

  create = (request: CreateLabRequest): Promise<LabEntity> => {
    const data = CreateLabRequest.toJSON(request);
    const promise = rpcClient.request('enterpriselab.Lab', 'Create', data);
    return promise.then((data) => LabEntity.fromJSON(data));
  };

  get = (request: GetLabRequest): Promise<LabEntity> => {
    const data = GetLabRequest.toJSON(request);
    const promise = rpcClient.request('enterpriselab.Lab', 'Get', data);
    return promise.then((data) => LabEntity.fromJSON(data));
  };

  update = (request: UpdateLabRequest): Promise<LabEntity> => {
    const data = UpdateLabRequest.toJSON(request);
    const promise = rpcClient.request('enterpriselab.Lab', 'Update', data);
    return promise.then((data) => LabEntity.fromJSON(data));
  };

  delete = (request: DeleteLabRequest): Promise<Empty> => {
    const data = DeleteLabRequest.toJSON(request);
    const promise = rpcClient.request('enterpriselab.Lab', 'Delete', data);
    return promise.then((data) => Empty.fromJSON(data));
  };

  list = (request: ListLabsRequest): Promise<ListLabsResponse> => {
    const data = ListLabsRequest.toJSON(request);
    const promise = rpcClient.request('enterpriselab.Lab', 'List', data);
    return promise.then((data) => ListLabsResponse.fromJSON(data));
  };
}

export interface LabEntity {
  /** Unique identifier of the lab */
  labId: string;
  /** Name of the lab */
  name: string;
  /** Description of the lab */
  description: string;
  /** User who created the record */
  createdBy: string;
  /** Timestamp for the creation of the record */
  createdAt: Date | undefined;
  /** User who modified the record */
  modifiedBy: string;
  /** Timestamp for the last update of the record */
  modifiedAt: Date | undefined;
}

export const LabEntity = {
  fromJSON(object: any): LabEntity {
    console.log(object);
    return {
      labId: isSet(object.labId) ? String(object.labId) : '',
      name: isSet(object.name) ? String(object.name) : '',
      description: isSet(object.description) ? String(object.description) : '',
      createdBy: isSet(object.createdBy) ? String(object.createdBy) : '',
      createdAt: isSet(object.createdAt)
        ? fromJsonTimestamp(object.createdAt)
        : undefined,
      modifiedBy: isSet(object.modifiedBy) ? String(object.modifiedBy) : '',
      modifiedAt: isSet(object.modifiedAt)
        ? fromJsonTimestamp(object.modifiedAt)
        : undefined,
    };
  },

  toJSON(message: LabEntity): unknown {
    const obj: any = {};
    message.labId !== undefined && (obj.labId = message.labId);
    message.name !== undefined && (obj.name = message.name);
    message.description !== undefined &&
      (obj.description = message.description);
    message.createdBy !== undefined && (obj.createdBy = message.createdBy);
    message.createdAt !== undefined &&
      (obj.createdAt = message.createdAt.toISOString());
    message.modifiedBy !== undefined && (obj.modifiedBy = message.modifiedBy);
    message.modifiedAt !== undefined &&
      (obj.modifiedAt = message.modifiedAt.toISOString());
    return obj;
  },
};

/** Request to create a single lab in LabServ */
export interface CreateLabRequest {
  /** Name of the lab */
  name: string;
  /** Description of the lab */
  description: string;
  /** User who created the record */
}

export const CreateLabRequest = {
  toJSON(message: CreateLabRequest): unknown {
    const obj: any = {};
    message.name !== undefined && (obj.name = message.name);
    message.description !== undefined &&
      (obj.description = message.description);
    return obj;
  },
};

// Request to delete a single lab from EnterpriseLab.
export interface DeleteLabRequest {
  /** Unique identifier of the lab */
  id: string;
}

export const DeleteLabRequest = {
  toJSON(message: DeleteLabRequest): unknown {
    const obj: any = {};
    message.id !== undefined && (obj.name = message.id);
    return obj;
  },
};

/** Gets a Lab resource. */
export interface GetLabRequest {
  /**
   * The name of the lab to retrieve.
   * Format: publishers/{publisher}/labs/{lab}
   */
  id: string;
}

export const GetLabRequest = {
  toJSON(message: GetLabRequest): unknown {
    const obj: any = {};
    message.id !== undefined && (obj.id = message.id);
    return obj;
  },
};

/** Request to list all labs in EnterpriseLab. */
export interface ListLabsRequest {
  /** Fields to include on each result */
  readMask: string[] | undefined;
  /** Number of results per page */
  pageSize: number;
  /** Page token from a previous page's ListLabsResponse */
  pageToken: string;
}

/** Response to ListLabsRequest. */
export interface ListLabsResponse {
  /** The result set. */
  labs: LabEntity[];
  /**
   * A page token that can be passed into future requests to get the next page.
   * Empty if there is no next page.
   */
  nextPageToken: string;
}

export const ListLabsRequest = {
  toJSON(message: ListLabsRequest): unknown {
    const obj: any = {};
    message.readMask !== undefined &&
      (obj.readMask = FieldMask.toJSON(FieldMask.wrap(message.readMask)));
    message.pageSize !== undefined &&
      (obj.pageSize = Math.round(message.pageSize));
    message.pageToken !== undefined && (obj.pageToken = message.pageToken);
    return obj;
  },
};

export const ListLabsResponse = {
  fromJSON(object: any): ListLabsResponse {
    return {
      labs: Array.isArray(object?.labs)
        ? object.labs.map((e: any) => LabEntity.fromJSON(e))
        : [],
      nextPageToken: isSet(object.nextPageToken)
        ? String(object.nextPageToken)
        : '',
    };
  },
};

/** Request to update a single lab in EnterpriseLab. */
export interface UpdateLabRequest {
  /** The existing lab to update in the database. */
  lab: LabEntity | undefined;
  /** The list of fields to update. */
  updateMask: string[] | undefined;
}

export const UpdateLabRequest = {
  toJSON(message: UpdateLabRequest): unknown {
    const obj: any = {};
    message.lab !== undefined &&
      (obj.lab = message.lab ? LabEntity.toJSON(message.lab) : undefined);
    message.updateMask !== undefined &&
      (obj.updateMask = FieldMask.toJSON(FieldMask.wrap(message.updateMask)));
    return obj;
  },
};
