<?php

namespace Bodies;

class Fluent
{
    private $a;

    public function always($value)
    {
        if ($value) {
            return $this;
        }
        $this->a = array_map(function () {
            return 1;
        }, [1]);

        return $this;
    }

    public function sometimes($value)
    {
        if ($value) {
            return $this;
        }

        return clone $this;
    }

    public function bare($value)
    {
        if ($value) {
            return;
        }

        return $this;
    }

    public function never(): void
    {
        $this->a = null;
    }

    public function closure(): \Closure
    {
        return function () {
            return $this;
        };
    }

    public function generator(): \Generator
    {
        yield 1;

        return $this;
    }
}
