<?php
namespace Genericvartags;

/** @template T */
final class Box
{
    /** @param T $value */
    public function __construct(public $value) {}
}

/**
 * @param Box<int> $ints
 * @param Box<int|string> $scalars
 * @param Box<int>|Box<string> $either
 */
function tags(Box $ints, Box $scalars, Box $either): void
{
    /** @var Box<int|string> $wider */
    $wider = $ints;
    /** @var Box<int> $narrower */
    $narrower = $scalars;
    /** @var Box<int> $one */
    $one = $either;
    /** @var Box<float> $other */
    $other = $either;
    var_dump($wider, $narrower, $one, $other);
}
