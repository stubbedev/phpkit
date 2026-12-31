<?php

namespace Store\Policies;

class OrderPolicy
{
    public function before(): ?bool
    {
        return null;
    }

    public function refund(): bool
    {
        return $this->own();
    }

    private function own(): bool
    {
        return true;
    }
}
