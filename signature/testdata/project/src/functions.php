<?php

declare(strict_types=1);

/**
 * @param list<int> $all
 */
function total(array $all, int &$count, ?string $name = null, string ...$more): int
{
    return $count = count($all);
}

/** @deprecated */
function untyped($any = [])
{
}

const LIMIT = 9;
