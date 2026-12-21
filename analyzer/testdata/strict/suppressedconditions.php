<?php

namespace SuppressedConditions;

function removed(string|int $path, ?string $other): string
{
    if (@is_string($path)) {
        return $path;
    }
    if (!@is_string($other)) {
        return $other;
    }
    return $other;
}
