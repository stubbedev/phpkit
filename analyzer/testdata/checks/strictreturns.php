<?php

declare(strict_types=1);

namespace App\StrictReturns;

final class Text
{
    public function __toString(): string
    {
        return 'a';
    }
}

function text(bool $b): ?string { return $b ? new Text() : null; }
function float(bool $b): ?float { return $b ? 1 : null; }
function truth(bool $b): ?bool { return $b ? 1 : null; }
