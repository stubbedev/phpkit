<?php

namespace App\Iteration;

class Plain
{
}

/**
 * @param list<string>|false $maybe
 * @param array<string, int>|null $nullable
 * @param \Traversable<int, string> $traversable
 */
function iterate($maybe, $nullable, \Traversable $traversable, Plain $plain, int $number, string $dir): void
{
    foreach ($maybe as $item) {
    }
    foreach ($nullable as $item) {
    }
    foreach ($traversable as $item) {
    }
    foreach ($plain as $item) {
    }
    foreach ($number as $item) {
    }
    foreach (scandir($dir) as $entry) {
    }
}
