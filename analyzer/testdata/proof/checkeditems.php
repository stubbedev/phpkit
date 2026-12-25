<?php
namespace CheckedItems;

/** @param array{size: int, limit?: int} $c */
function after(array $c): void
{
    if ($c['limit'] !== null) {
        echo 1;
    }
    if (!is_int($c['size'])) {
        throw new \LogicException();
    }
}

/** @param array{size: int, limit?: int} $c */
function within(array $c): void
{
    if ($c['limit'] === 4) {
        if (!is_int($c['size'])) {
            throw new \LogicException();
        }
    }
}

/** @param array{size: int, limit?: int} $c */
function looped(array $c): void
{
    foreach (['limit', 'size'] as $k) {
        if ($c[$k] !== null) {
            echo 1;
        }
    }
    if (!is_int($c['size'])) {
        throw new \LogicException();
    }
}

function known(int $size): void
{
    $c = ['size' => $size];
    if (rand() > 1) {
        $c['limit'] = 4;
    }
    if (isset($c['limit']) && $c['limit'] === 4) {
        echo 1;
    }
    if (!is_int($c['size'])) {
        throw new \LogicException();
    }
}
