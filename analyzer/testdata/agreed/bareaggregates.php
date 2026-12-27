<?php

namespace Agreed\BareAggregates;

class Rows implements \IteratorAggregate
{
    public function getIterator(): \Traversable
    {
        return new \ArrayIterator([]);
    }
}

function takes(string $row): void
{
}

function walk(Rows $rows): void
{
    foreach ($rows as $row) {
        takes($row);
    }
}
