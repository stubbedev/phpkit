<?php

namespace Aliasvalues;

/**
 * @phpstan-type Tree array<array-key, \Countable|array>
 * @phpstan-type Fine array<string, int>
 * @phpstan-type Deep array{a: array, b: list<iterable>}
 */
class A
{
    /** @var Tree */
    public $t;

    /** @return Tree */
    public static function a(): array
    {
        return [];
    }

    /** @param Tree $x
     * @return Fine */
    public static function b(array $x): array
    {
        return [];
    }

    /** @return Deep */
    public static function c(): array
    {
        return ['a' => [], 'b' => []];
    }
}

/** @phpstan-import-type Tree from A */
class B
{
    /** @return Tree */
    public static function a(): array
    {
        return [];
    }
}

interface Arr
{
    /** @return array */
    public function toArray();

    /** @return array<string, int> */
    public function toMap(): array;
}

class C implements Arr
{
    public function toArray(): array
    {
        return [];
    }

    public function toMap(): array
    {
        return [];
    }
}

trait M
{
    /**
     * @param string $m
     * @param array $p
     * @return mixed
     */
    public function __call($m, $p)
    {
        return 1;
    }
}

class T
{
    use M;
}

class U
{
    use M {
        __call as macroCall;
    }

    /**
     * @param string $m
     * @param array $p
     * @return mixed
     */
    public function __call($m, $p)
    {
        return $this->macroCall($m, $p);
    }
}
