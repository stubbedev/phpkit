<?php

namespace Resting;

final class Deep extends Kept
{
    public function __isset(string $name): bool
    {
        return true;
    }
}
