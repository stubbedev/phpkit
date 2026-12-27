<?php

namespace Proof\DeepReferences;

function change(mixed &$value): void
{
    $value = 5;
}

/** @param array<mixed> $rows */
function writtenInRows(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d'];
    $deep = 1;
    $rows['a']['b']['c']['d'] = 5;

    return $deep === 1;
}

/** @param array<mixed> $rows */
function writtenThroughVariable(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d'];
    $rows['a']['b']['c']['d'] = 1;
    $deep = 5;

    return $rows['a']['b']['c']['d'] === 1;
}

/** @param array<mixed> $rows */
function writtenAbove(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d']['e'];
    $deep = 1;
    $row = &$rows['a']['b'];
    $row['c']['d']['e'] = 5;

    return $deep === 1;
}

/** @param array<mixed> $rows */
function writtenThroughAnother(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d'];
    $other = &$rows['a']['b']['c']['d'];
    $deep = 1;
    $other = 5;

    return $deep === 1;
}

/** @param array<mixed> $rows */
function passedOn(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d'];
    $same = &$deep;
    $deep = 1;
    change($rows['a']['b']['c']['d']);

    return $same === 1;
}

final class Holder
{
    /** @var array<mixed> */
    public array $rows = [];

    public function writtenInProperty(): bool
    {
        $deep = &$this->rows['a']['b']['c']['d'];
        $deep = 1;
        $this->rows['a']['b']['c']['d'] = 5;

        return $deep === 1;
    }

    public function writtenByMethod(): bool
    {
        $deep = &$this->rows['a']['b']['c']['d'];
        $deep = 1;
        $this->write();

        return $deep === 1;
    }

    private function write(): void
    {
        $this->rows['a']['b']['c']['d'] = 5;
    }
}

/** @param array<mixed> $rows */
function stillCertain(array $rows): bool
{
    $deep = &$rows['a']['b']['c']['d'];
    $deep = 1;

    return $deep === 1;
}
