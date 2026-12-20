<?php
namespace App\ImpureCalls;

/** @phpstan-impure */
function record(string $line): void
{
    echo $line;
}

/** @phpstan-pure */
function measured(string $line): int
{
    record($line);
    return strlen($line);
}

final class Meter
{
    /** @phpstan-impure */
    public function tick(): void
    {
        echo 'tick';
    }

    /** @phpstan-pure */
    public function width(string $line): int
    {
        $this->tick();
        return strlen($line);
    }
}
