<?php

namespace Loose\Arraysforobjects;

function hashed(object $o): int
{
    return spl_object_id($o);
}

/** @param array<string> $list */
function given(array $list, array|\Countable $either): int
{
    return hashed($list) + hashed($either);
}
