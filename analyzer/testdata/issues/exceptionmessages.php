<?php

namespace ExceptionMessages;

final class Shown extends \Exception
{
    public function __toString(): string
    {
        return '--> ' . $this->message . strlen($this->message);
    }

    public function shorten(): void
    {
        $this->message = substr($this->message, 0, 10);
    }

    public function number(): void
    {
        $this->message = 5;
    }
}

final class Failed extends \RuntimeException
{
    public function first(): string
    {
        return $this->message;
    }

    public function count(): int
    {
        return $this->message;
    }
}
