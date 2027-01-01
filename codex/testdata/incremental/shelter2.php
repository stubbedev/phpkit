<?php

namespace Zoo;

class Shelter
{
    protected $open = ['mon', 'tue'];
    public ?Kennel $kennel = null;

    public function getOpen(): array { return $this->open; }

    public function guests(): int { return 1; }

    public function size(int $of = 1): int { return $of; }
}
