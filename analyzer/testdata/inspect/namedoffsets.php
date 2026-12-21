<?php

namespace NamedOffsets;

/** @param array<string, mixed> $payload */
function validated(array $payload): string
{
    foreach (['iv', 'value'] as $item) {
        if (!isset($payload[$item]) || !is_string($payload[$item])) {
            return '';
        }
    }
    $iv = $payload['iv'];
    $value = $payload['value'];
    $mac = $payload['mac'];
    return $iv . $value;
}
