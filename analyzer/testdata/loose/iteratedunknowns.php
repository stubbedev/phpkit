<?php

namespace IteratedUnknowns;

/**
 * @param Missing|array<int, int> $besideArray
 * @param Missing|\Countable $partly
 */
function loops(?Missing $nullable, $besideArray, $partly): void
{
    foreach ($nullable as $item) {
        echo gettype($item);
    }
    foreach ($besideArray as $item) {
        echo gettype($item);
    }
    foreach ($partly as $item) {
        echo gettype($item);
    }
}

function thrown(?Missing $nullable, Missing|\Exception $either): void
{
    if (rand() === 1) {
        throw $nullable;
    }
    throw $either;
}
