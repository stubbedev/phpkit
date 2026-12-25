<?php

final class Failure extends Exception
{
    public string $path = '';

    public function __construct(string $path)
    {
        $this->path = $path;
        parent::__construct($path);
    }
}

final class Plain
{
    public function __construct(public string $path)
    {
    }
}

final class Written
{
    public string $path = '';

    public function __construct(string $path)
    {
        $this->path = $path;
    }
}

abstract class Number
{
    protected int $value = 0;

    /** @pure */
    abstract public function negated(): int;

    /** @pure */
    public function doubled(): int
    {
        return 2;
    }

    /** @pure */
    public function absolute(): int
    {
        return $this->negated() + $this->kept();
    }

    public function kept(): int
    {
        return $this->value;
    }

    public function computed(): int
    {
        return $this->value + 1;
    }
}

final class Whole extends Number
{
    public function negated(): int
    {
        return -1;
    }

    /** {@inheritDoc} */
    public function doubled(): int
    {
        return 4;
    }

    /** @pure */
    public static function made(Whole $that): int
    {
        return $that->negated() + $that->doubled() + $that->kept() + $that->computed();
    }

    /** @psalm-mutation-free */
    public function read(string $path): string
    {
        if ($path === 'a') {
            throw new Failure($path);
        }
        if ($path === 'b') {
            return (new Plain($path))->path;
        }
        if ($path === 'c') {
            return (new Written($path))->path;
        }
        $this->change();
        $this->computed();
        $this->kept();

        return $path;
    }

    public function change(): void
    {
        $this->value = 2;
    }
}
