<?php

namespace Zoo;

class Shelter
{
    protected $open = ['mon', 'tue'];
    public ?Shelter $kennel = null;

    public function getOpen(): array { return $this->open; }

    #[Counted]
    public function guests(): int { return 1; }

    public function size(int $of = 1): int { return $of; }

    public function getSize(): int { return 1; }

    public function __destruct() {}
}
