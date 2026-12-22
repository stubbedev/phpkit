<?php

namespace App\Implicit\Unpacking;

function spread(int ...$values): void
{
}

/**
 * @template T
 * @param T $bare
 * @return list<mixed>
 */
function unpack($bare, mixed $explicit, $implicit): array
{
    spread(...$bare);
    spread(...$explicit);
    spread(...$implicit);

    return [...$bare, ...$explicit, ...$implicit];
}
