<?php

namespace Zoo;

class Apprentice extends Keeper implements \Countable
{
    use Sweeps { sweep as feed; }

    public function count(): int { return 1; }
}

trait Sweeps
{
    public function sweep(array &$floors): void {}
}
