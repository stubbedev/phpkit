<?php

namespace Zoo;

class Shelter
{
    protected $open = ['mon'];
    public ?Kennel $kennel = null;

    public function getOpen(): array { return $this->open; }

    #[Listed]
    public function guests(): int { return 1; }

    public function size(): int { return 1; }
}
