<?php

declare(strict_types=1);

namespace MixedBytes;

function stored(mixed $given): string
{
    $text = 'abc';
    $text[0] = $given;

    return $text;
}

/** @param array<string, string> $texts */
function storedWithin(array $texts, mixed $given): string
{
    $texts['k'] = 'v';
    $texts['k'][0] = $given;

    return $texts['k'];
}

function known(): string
{
    $text = 'abc';
    $text[0] = 'x';

    return $text;
}
