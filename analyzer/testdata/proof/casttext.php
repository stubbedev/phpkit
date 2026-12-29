<?php

namespace Proof\CastText;

/** @return non-empty-string */
function text(string $value): string
{
    return (string) $value !== '' ? $value : 'none';
}

function orNull(?string $value): string
{
    return '' !== (string) $value ? $value : 'none';
}

/** @return int|non-empty-string */
function orFalse(int|string|false $value): int|string
{
    if ((string) $value === '') {
        return 'none';
    }

    return $value;
}

function equal(?string $value): string
{
    return (string) $value === 'a' ? $value : 'none';
}

function empties(?string $value): string
{
    return (string) $value === '' ? $value : 'none';
}

function another(?string $value): string
{
    return (string) $value !== 'a' ? $value : 'none';
}
