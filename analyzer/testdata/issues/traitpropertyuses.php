<?php

namespace App\TraitPropertyUses;

trait Fills
{
    public function fill(): void
    {
        $this->filled = 1;
        echo $this->readByTrait;
    }
}

final class UsesTrait
{
    use Fills;

    private int $filled;
    private int $readByTrait = 1;
    private int $onlyWritten = 1;
    private int $onlyRead;

    public function total(): int
    {
        return $this->filled + $this->onlyRead;
    }
}
