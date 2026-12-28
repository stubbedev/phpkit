<?php

namespace Shape;

/** @extends Figure<int> */
class Square extends Figure
{
    use Counts;

    const SIDES = 4;

    public function area(): int
    {
        return $this->held() * $this->held();
    }

    public function draw(string $with, int $times = 1): string
    {
        return parent::draw($with, $times) . $this->next();
    }
}
