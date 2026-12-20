<?php

namespace App\Remembered;

final class Stream
{
    public function code(): string
    {
        return '';
    }
}

final class Printer
{
    private ?Stream $tokens = null;

    private function reset(): void
    {
        $this->tokens = null;
    }

    public function current(): ?Stream
    {
        return $this->tokens;
    }

    public function print(): string
    {
        $this->tokens = new Stream();
        $this->reset();
        return $this->tokens->code();
    }

    public function printCurrent(): string
    {
        if ($this->current() !== null) {
            $this->reset();
            return $this->current()->code();
        }
        return '';
    }
}
