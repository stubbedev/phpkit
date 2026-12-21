<?php

namespace Checks\Negations;

function negated(\stdClass $object): int
{
    if (! $object) {
        return 1;
    }
    $flag = false;
    if (! $flag) {
        return 2;
    }

    return 3;
}
