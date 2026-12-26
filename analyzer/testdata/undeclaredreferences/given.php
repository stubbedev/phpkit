<?php

namespace Undeclared\References;

final class Gives
{
    private $returned = 1;
    private $yielded = 1;
    private $arrow = 1;
    private $kept = 1;

    public function &returned()
    {
        return $this->returned;
    }

    public function &yielded()
    {
        yield $this->yielded;
    }

    public function arrow()
    {
        return fn&() => $this->arrow;
    }

    public function kept()
    {
        return $this->kept;
    }

    public function read()
    {
        $returned = $this->returned;
        $yielded = $this->yielded;
        $arrow = $this->arrow;
        $kept = $this->kept;
    }
}

final class Walked
{
    private $walked = 1;

    public function read()
    {
        array_walk($this, function (&$value) {
            $value = 'x';
        });
        $walked = $this->walked;
    }
}

final class Iterated
{
    private $iterated = 1;

    public function read()
    {
        foreach ($this as &$value) {
            $value = 'x';
        }
        $iterated = $this->iterated;
    }
}

function write(Gives $gives)
{
    $value = &$gives->returned();
    $value = 'x';
    $gives->read();
}
