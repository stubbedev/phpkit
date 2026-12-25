<?php

/** @return array<int, mixed> */
function mapped(array $items, callable $callback): array
{
    return array_map($callback, $items);
}
