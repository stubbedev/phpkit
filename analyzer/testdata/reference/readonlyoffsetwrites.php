<?php

namespace ReadonlyOffsetWrites;

final class Holder
{
    /**
     * @param list<int> $list
     * @param \ArrayObject<int, int> $storage
     */
    public function __construct(public readonly array $list, public readonly string $text, public readonly \ArrayObject $storage)
    {
    }

    public function change(): void
    {
        $this->list[] = 1;
        $this->list[0]++;
        $this->text[0] = 'a';
        fill($this->list[0]);
    }

    public function keep(): int
    {
        $this->storage[1] = 1;
        $list = $this->list;
        $list[0] = 2;
        fill($list[0]);

        return count($list);
    }
}

function fill(int &$number): void
{
    $number = 1;
}

function outside(Holder $holder): void
{
    $holder->list[0]++;
    fill($holder->list[0]);
}
