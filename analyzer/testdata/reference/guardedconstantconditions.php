<?php

namespace Guardedconstantconditions;

function on(): bool
{
    if (\defined('GUARDED_CONDITION_A') && GUARDED_CONDITION_A) {
        return true;
    }

    return \defined('GUARDED_CONDITION_B') && !GUARDED_CONDITION_B;
}
