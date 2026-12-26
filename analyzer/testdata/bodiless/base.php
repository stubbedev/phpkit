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

trait Prepares
{
    protected function prepare(): void
    {
        $this->size = 1;
    }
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
