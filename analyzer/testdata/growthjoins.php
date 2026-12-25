<?php
namespace Growth;

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public $value) {}

    /**
     * @template U
     * @param U $other
     * @return Box<array{T, U}>
     */
    public function with($other): Box { return new Box([$this->value, $other]); }
}

function picks(string $key): bool { return strlen($key) > 3; }

/**
 * @template T
 * @param T $t
 */
function joined(string $key, $t): mixed
{
    $s = ['p' => ['id' => 1]];
    $o = new Box(['id' => 1]);
    /* repeated */
    return [$s, $o];
}
