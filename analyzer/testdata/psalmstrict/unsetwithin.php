<?php

namespace UnsetWithin;

/** @param array{body: string, headers?: array<string, string>} $e */
function decode(array $e): void
{
    echo $e['body'];
}

/** @param array{body: string, headers?: array<string, string>} $e */
function unsetWithin(array $e): void
{
    unset($e['headers']['sign']);
    decode($e);
}

/** @param array{body: string, headers: array<string, string>|null} $e */
function unsetInNull(array $e): void
{
    unset($e['headers']['sign']);
    decode($e);
}
