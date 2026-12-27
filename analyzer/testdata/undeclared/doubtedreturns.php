<?php

namespace Undeclared\DoubtedReturns;

function given(callable $callable)
{
    $value = 1;
    $callable($value);

    return $value;
}

function handedOn(callable $callable)
{
    return given($callable);
}

final class Counter
{
    private $count = 0;

    public function countedBy(callable $callable): void
    {
        $count = 1;
        $callable($count);
        $this->count = $count;
    }

    public function counted()
    {
        return $this->count;
    }

    public function isText(): bool
    {
        return is_string($this->count);
    }

    public function takesText(callable $callable): bool
    {
        $count = 1;
        $callable($count);

        return $this->takes($count);
    }

    private function takes($count): bool
    {
        return is_string($count);
    }
}

function reaches(callable $callable): void
{
    echo is_string(given($callable)) ? "given\n" : '';
    echo is_string(handedOn($callable)) ? "handed on\n" : '';
    $value = given($callable);
    echo is_string($value) ? "stored\n" : '';
    $counter = new Counter();
    $counter->countedBy($callable);
    echo is_string($counter->counted()) ? "counted\n" : '';
    echo $counter->isText() ? "is text\n" : '';
    echo $counter->takesText($callable) ? "takes text\n" : '';
}

reaches(function (mixed &$value): void {
    $value = 'text';
});
