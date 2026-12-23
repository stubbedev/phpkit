<?php

declare(strict_types=1);

namespace Difftest\Verified;

/** @param array<string, mixed> $values */
function walkAll(array $values, \Closure $each): void
{
    array_walk_recursive($values, $each);
}
