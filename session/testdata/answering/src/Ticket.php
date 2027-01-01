<?php

namespace Answering;

final class Ticket
{
    private int $number;

    public function __construct(int $number)
    {
        /* numbered */
        $this->number = $number;
    }

    public function number(): int
    {
        return $this->number;
    }
}
