<?php

use Illuminate\Http\Testing\File;

try {
    (new SplFileInfo(__DIR__.'/missing'))->getSize();

    return false;
} catch (RuntimeException) {
}

foreach (["\xff", NAN, fopen('php://memory', 'r')] as $value) {
    foreach ([0, JSON_PARTIAL_OUTPUT_ON_ERROR] as $options) {
        try {
            if (!is_string(json_encode([$value], $options | JSON_THROW_ON_ERROR))) {
                return false;
            }
        } catch (JsonException) {
        }
    }
}

return is_int(File::create('a')->getSize());
