<?php

namespace ReboundClosures;

function rebound(): ?\Closure
{
    return \Closure::bind(static function ($file, $line = null): void {}, null, null);
}

/** @param array<mixed> $values */
function walked(array $values): void
{
    array_walk_recursive($values, function ($value): void {});
}
