<?php

namespace Bodiless;

abstract class Sometimes
{
    public function __construct(bool $ready)
    {
        if ($ready) {
            $this->prepare();
        }
    }

    abstract protected function prepare(): void;
}

abstract class Either
{
    public function __construct(bool $ready)
    {
        if ($ready) {
            $this->prepare();
        } else {
            $this->prepare();
        }
    }

    abstract protected function prepare(): void;
}

abstract class Always
{
    public function __construct()
    {
        $this->prepare();
    }

    abstract protected function prepare(): void;
}

final class Reader
{
    public function name()
    {
        return 'reader';
    }

    public function names()
    {
        yield 'a' => 1;
    }

    public function count(array &$found)
    {
        $found = [1];
    }
}

function label()
{
    return 'label';
}

function wrapped($any)
{
    return 'x' . $any;
}

function kept($any)
{
    return $any;
}

final class Magic
{
    public function read()
    {
        return $this->nope;
    }

    public function __get(string $name)
    {
        echo $name;
    }
}

final class Simple
{
    private int $size = 1;

    public function read()
    {
        return $this->size;
    }
}
