<?php

namespace WiderDeclaredReturns;

function lengths(string $s): void
{
    echo grapheme_strlen($s) ?? 0;
    echo strlen($s) ?? 0;
}

function messages(int $code): void
{
    echo curl_strerror($code) ?? 'unknown';
    echo curl_multi_strerror($code) ?? 'unknown';
    echo xml_error_string($code) ?? 'unknown';
    echo gettype($code) ?? 'unknown';
}
