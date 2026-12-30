<?php

namespace Zoo;

class Apprentice extends Keeper
{
    use Sweeps { sweep as clean; }
}

trait Sweeps
{
    public function sweep(array &$floors): void {}
}
