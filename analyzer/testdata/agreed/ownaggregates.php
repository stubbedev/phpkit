<?php

namespace Agreed\OwnAggregates;

class Unsaid extends \DatePeriod
{
    public function getIterator(): \Generator
    {
        yield 'a' => new \DateTime();
    }

    public function first(): ?\DateTime
    {
        foreach ($this as $date) {
            return $date;
        }
        return null;
    }

    /** @return array<\DateTime> */
    public function all(): array
    {
        return iterator_to_array($this);
    }
}

class Said extends \DatePeriod
{
    /** @return \Generator<string, int> */
    public function getIterator(): \Generator
    {
        yield 'a' => 1;
    }

    public function first(): ?\DateTime
    {
        foreach ($this as $number) {
            return $number;
        }
        return null;
    }
}

class Inherited extends Said
{
    public function key(): ?int
    {
        foreach ($this as $key => $number) {
            return $key;
        }
        return null;
    }
}

class Period extends \DatePeriod
{
    public function first(): ?\DateTime
    {
        foreach ($this as $date) {
            return $date;
        }
        return null;
    }
}
