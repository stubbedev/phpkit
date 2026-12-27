<?php

namespace DeadWrites\CopiedReferences;

function byItem(): int
{
    $rows = ['a' => 1, 'b' => 2];
    $row = &$rows['a'];
    $copy = $rows;
    $copy['a'] = 5;

    return $row;
}

function byUnset(): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $copy = $rows;
    $copy['b'] = 2;
    unset($row);
    $copy['a'] = 5;

    return $rows['a'];
}

function byLiteral(): int
{
    $value = 1;
    $rows = ['a' => &$value];
    $copy = $rows;
    $copy['a'] = 5;

    return $value;
}

function byAssignment(): int
{
    $value = 1;
    $rows = [];
    $rows['a'] = &$value;
    $copy = $rows;
    $copy['a'] = 5;

    return $value;
}

function byLoop(): int
{
    $rows = [1, 2];
    foreach ($rows as &$row) {
        $row++;
    }
    $copy = $rows;
    $copy[1] = 5;

    return $rows[1];
}

function byDestructuring(): int
{
    $rows = [1, 2];
    [&$row] = $rows;
    $copy = $rows;
    $copy[0] = 5;

    return $row;
}

function byCopies(): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $first = $rows;
    $second = ['in' => $first];
    $second['in']['a'] = 5;

    return $row;
}

function byMerge(): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $copy = array_merge($rows, ['b' => 2]);
    $copy['a'] = 5;

    return $row;
}

function byChoice(bool $some): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $copy = $some ? $rows : [];
    $copy['a'] = 5;

    return $row;
}

function byWalk(): int
{
    $value = 1;
    $rows = [['a' => &$value]];
    foreach ($rows as $copy) {
        $copy['a'] = 5;
    }

    return $value;
}

function byTaking(): int
{
    $value = 1;
    $rows = [['a' => &$value]];
    [$copy] = $rows;
    $copy['a'] = 5;

    return $value;
}

function byOffset(): int
{
    $value = 1;
    $rows = [['a' => &$value]];
    $copy = $rows[0];
    $copy['a'] = 5;

    return $value;
}

function byNesting(): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $copy = $first = $rows;
    $copy['a'] = 5;

    return $row + count($first);
}

final class Holder
{
    /** @var array{a: int} */
    private array $rows = ['a' => 1];

    public function byProperty(): int
    {
        $row = &$this->rows['a'];
        $copy = $this->rows;
        $copy['a'] = 5;

        return $row;
    }
}

/** @return array{a: int} */
function withoutReference(): array
{
    $rows = ['a' => 1];
    $copy = $rows;
    $copy['a'] = 5;

    return $rows;
}

function replaced(): int
{
    $rows = ['a' => 1];
    $row = &$rows['a'];
    $copy = $rows;
    $row = count($copy);
    $copy = 5;

    return $row;
}
