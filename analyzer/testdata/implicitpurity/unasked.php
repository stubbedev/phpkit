<?php

namespace ImplicitPurity\Unasked;

final class LoudGet
{
    public function read()
    {
        return $this->missing;
    }

    public function __get(string $name)
    {
        echo $name;
        return 1;
    }
}

final class QuietGet
{
    public function read()
    {
        return $this->missing;
    }

    public function __get(string $name)
    {
        return $name;
    }
}

final class LoudOffset implements \ArrayAccess
{
    public function read()
    {
        return $this['key'];
    }

    public function offsetGet(mixed $offset): mixed
    {
        echo 1;
        return $offset;
    }

    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetSet(mixed $offset, mixed $value): void {}

    public function offsetUnset(mixed $offset): void {}
}

final class LoudText
{
    public function read(): string
    {
        return 'x' . $this;
    }

    public function __toString(): string
    {
        echo 1;
        return 'text';
    }
}

final class LoudItems implements \IteratorAggregate
{
    public function read(): int
    {
        $last = 0;
        foreach ($this as $item) {
            $last = 1;
        }
        return $last;
    }

    public function getIterator(): \Iterator
    {
        echo 1;
        return new \ArrayIterator([1]);
    }
}

function around(int $n): int
{
    return $n > 0 ? back($n - 1) : 0;
}

function back(int $n): int
{
    return around($n);
}

function plain(int $n): int
{
    return $n + 1;
}

function through(int $n): int
{
    return plain($n) + plain($n);
}

(new LoudGet())->read();
(new QuietGet())->read();
(new LoudOffset())->read();
(new LoudText())->read();
(new LoudItems())->read();
around(3);
through(3);
