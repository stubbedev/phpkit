<?php

namespace Zoo;

class Keeper
{
    public ?string $name = null;
    protected int $rounds = 0;

    public function feed(int &$amount): void {}

    public function rest(): void
    {
        unset($this->name);
        $walk = function (): void { $this->rounds = 1; $this->rest(); };
        $walk->call($this);
    }

    public function __get(string $name): mixed { return null; }
}
