<?php

namespace PsalmStrict\DescribedUnions;

class Base
{
    /** @var int|string */
    protected int|string $either = 1;

    protected int|\stdClass $native = 1;

    /** @var int */
    protected int|string $narrow = 1;
}

final class Child extends Base
{
    /** @var int */
    protected int|string $either = 1;

    /** @var int */
    protected int|\stdClass $native = 1;

    /** @var int */
    protected int|string $narrow = 1;

    /**
     * @param int $id
     * @param int $orNull
     * @param list<int> $list
     * @return int
     */
    public function told(int|string $id, int|string|null $orNull, array|string $list): int|string
    {
        echo intdiv($id, 1), intdiv($orNull, 1), count($list), intdiv($this->narrow, 1);

        return $id;
    }

    public function call(): int
    {
        return $this->told(1, 2, [3]);
    }

    public function wrong(): int
    {
        return $this->told('a', null, 'b');
    }

    public function walk(object $of): void
    {
        array_walk($of, static function (mixed $value): void {
            echo gettype($value);
        });
    }
}

class Told
{
    /** @param string|list<string> $ending */
    public function endsWith(string|iterable $ending): bool
    {
        return $ending === '';
    }
}

final class Untold extends Told
{
    #[\Override]
    public function endsWith(string|iterable|self $ending): bool
    {
        return $ending instanceof self;
    }
}
