<?php
namespace DocBranches;

/** @param int $x */
function documented($x): int
{
    if (is_string($x)) {
        return strlen($x) + $x->length;
    }

    return $x;
}

function native(int $x): int
{
    if (is_string($x)) {
        return $x->length;
    }

    return $x;
}

/** @param int $x */
function otherwise($x): int
{
    if (!is_string($x)) {
        return $x;
    } else {
        return $x->length;
    }
}
