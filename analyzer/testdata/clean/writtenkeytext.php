<?php

namespace Clean\WrittenKeyText;

/** @param array-key|null $key */
function marked($key, bool $marks): string
{
    if ($marked = $marks) {
        $key[4] = 'a';
    }
    if (!is_string($key)) {
        return '';
    }

    return $marked ? $key : $key . '.';
}

/** @param scalar $value */
function rewritten($value): string
{
    $value[0] = 'a';

    return is_string($value) ? $value : '';
}
