<?php

/** @param array<mixed>|null $write */
function watched(?array $write): int|false
{
    $read = $except = null;

    return stream_select($read, $write, $except, 0);
}

try {
    watched(['no stream']);

    return false;
} catch (ValueError $error) {
    return str_contains($error->getMessage(), 'No stream arrays');
}
