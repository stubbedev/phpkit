<?php

namespace App\EmptyForeach;

/**
 * @param array{} $e
 * @param array{}|null $en
 * @param array{a?: int} $op
 * @param array{}|int $ei
 * @param array{}|array<int> $ea
 * @param list<never> $ln
 */
function direct($e, $en, $op, $ei, $ea, $ln): void
{
    foreach ($e as $z) {
        echo 1;
    }
    foreach ($en as $z) {
        echo 1;
    }
    foreach ($op as $z) {
        echo 1;
    }
    foreach ($ei as $z) {
        echo 1;
    }
    foreach ($ea as $z) {
        echo 1;
    }
    foreach ($ln as $z) {
        echo 1;
    }
    foreach ([] as $z) {
        echo 1;
    }
    foreach ([...$e] as $z) {
        echo 1;
    }
    foreach (null as $z) {
        echo 1;
    }
    foreach (null ?? [] as $z) {
        echo 1;
    }
    foreach (new \ArrayIterator([]) as $z) {
        echo 1;
    }
}

/** @param array<int> $items */
function flow(array $items): void
{
    $seen = [];
    foreach ($items as $item) {
        foreach ($seen as $earlier) {
            echo $earlier;
        }
        $seen[] = $item;
    }
    $none = [];
    foreach ($items as $item) {
        foreach ($none as $never) {
            echo $item;
        }
    }
    $filled = [];
    if (count($items) > 1) {
        $filled[] = 1;
    }
    foreach ($filled as $value) {
        echo $value;
    }
    $referenced = [];
    $fill = function () use (&$referenced): void {
        $referenced[] = 1;
    };
    $fill();
    foreach ($referenced as $value) {
        echo $value;
    }
    if ($items === []) {
        foreach ($items as $value) {
            echo $value;
        }
    }
    preg_match('/a/', 'b', $matches);
    foreach ($matches as $value) {
        echo $value;
    }
}

final class Holder
{
    const NONE = [];

    /** @var array<int> */
    private array $items = [];

    public function walk(): void
    {
        foreach ($this->items as $value) {
            echo $value;
        }
        foreach (self::NONE as $value) {
            echo 1;
        }
        $this->items = [];
        foreach ($this->items as $value) {
            echo $value;
        }
        $this->items = [];
        $this->fill();
        foreach ($this->items as $value) {
            echo $value;
        }
    }

    private function fill(): void
    {
        $this->items[] = 1;
    }
}
