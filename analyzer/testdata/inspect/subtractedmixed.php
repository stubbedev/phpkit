<?php

function subtractedMixed(mixed $value): void
{
    if (is_int($value) || is_array($value)) {
        return;
    }
    $rest = $value;
}
