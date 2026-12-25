<?php

use Illuminate\Support\BinaryCodec;

return blank(null) === true && BinaryCodec::encode(null, 'uuid') === null && BinaryCodec::decode(null, 'ulid') === null;
