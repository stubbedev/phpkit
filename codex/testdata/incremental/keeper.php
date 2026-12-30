<?php

namespace Zoo;

class Keeper
{
    public ?string $name = null;
    protected int $rounds = 0;

    public function feed(int $amount): void {}

    public function rest(): void {}
}
