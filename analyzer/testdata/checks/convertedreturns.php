<?php

namespace App\ConvertedReturns;

final class Text
{
    private ?string $text = null;
    private ?float $number = null;
    private ?string $never = null;

    public function __toString(): string
    {
        return 'a';
    }

    public function keep(): void
    {
        $this->text = new self();
        $this->number = 1;
        $this->never = null;
        echo $this->text, $this->number, $this->never;
    }
}

function text(bool $b): ?string { return $b ? new Text() : null; }
function float(bool $b): ?float { return $b ? 1 : null; }
function number(bool $b): ?string { return $b ? 1 : null; }
function digits(bool $b): ?int { return $b ? '5' : null; }
function truth(bool $b): ?bool { return $b ? 1 : null; }
function either(bool $b): int|string { return $b ? 1.0 : 'a'; }
function maybeEither(float $f): int|string { return $f; }

function noText(): ?string { return null; }
function noFloat(string $s): float|string { return $s; }
function noInteger(bool $b): int|string { return $b ? new Text() : 'a'; }
function noString(bool $b): int|string { return $b ? true : 2; }
function onlyFloat(bool $b): string|float { return $b ? 1 : 2; }
