<?php

namespace UncallableUnions;

class Row
{
    public function id(): int
    {
        return 1;
    }
}

/** @param \ArrayAccess<string, mixed>|\stdClass $item */
function pivot($item): void
{
    $item->getRelations();
}

function plain(\stdClass $item): void
{
    $item->getRelations();
}

function counted(Row|int $row): void
{
    $row->missing();
}

function found(Row|\stdClass $row): int
{
    return $row->id();
}
