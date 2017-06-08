# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
from Crypto import Random
from Crypto.Cipher import AES

def _Pad(message):
  """Pads message to make sure the updated message size is a multiple
     of AES.block_size.

    To unpad, use chr(padding_string_length) as characters in padding strung.
  """
  block_size = AES.block_size
  padding_string_length = block_size - len(message) % block_size
  return message + padding_string_length * chr(padding_string_length)


def _UnPad(padded_message):
  """Unpads a string to it's original content."""
  if not padded_message:
    return None
  padding_string_length = ord(padded_message[-1])
  return padded_message[:-padding_string_length]


def Encrypt(key, message):
  """Encrypts message using provided key."""
  msg = _Pad(message)
  # The initialization vector to use for encryption or decryption.
  iv = Random.new().read(AES.block_size)
  cipher = AES.new(key, AES.MODE_CBC, iv)
  return base64.b64encode(iv + cipher.encrypt(msg))


def Decrypt(key, token):
  """Decrypts message using provided key."""
  decoded_msg = base64.b64decode(token)
  iv = decoded_msg[:AES.block_size]
  encrypted_message = decoded_msg[AES.block_size:]
  ciper = AES.new(key, AES.MODE_CBC, iv)
  return _UnPad(ciper.decrypt(encrypted_message))