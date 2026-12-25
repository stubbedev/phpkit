<?php

return !array_key_exists('blocked', stream_get_meta_data(fopen('php://temp', 'r')))
    && !array_key_exists('eof', stream_get_meta_data(fopen('data:,a', 'r')))
    && array_key_exists('blocked', stream_get_meta_data(fopen('php://memory', 'r')));
