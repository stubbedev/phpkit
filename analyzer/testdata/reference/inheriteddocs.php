<?php
namespace InheritedDocs;

interface Contract
{
    /**
     * @param int|string $given
     *
     * @return int|string
     */
    public function both($given);

    /** @return list<int> */
    public function rows(): array;

    /** @param int|string $given */
    public function silent($given): void;
}

abstract class Narrower implements Contract
{
    /**
     * @param string $given
     *
     * @return int
     */
    public function both($given)
    {
        return 1;
    }

    /** @return array<string, int> */
    public function rows(): array
    {
        return [];
    }

    public function silent($given): void
    {
    }
}

class Inheriting extends Narrower
{
    public function both($given)
    {
        return 2;
    }

    public function rows(): array
    {
        return [];
    }

    public function silent($given): void
    {
    }
}

interface Rows
{
    public function all(): array;

    public function take(array $rows): void;
}

abstract class DocumentedRows implements Rows
{
    /** @return list<int> */
    public function all(): array
    {
        return [];
    }

    /** @param list<int> $rows */
    public function take(array $rows): void
    {
    }
}

class InheritedRows extends DocumentedRows
{
    public function all(): array
    {
        return [1];
    }

    public function take(array $rows): void
    {
    }
}
