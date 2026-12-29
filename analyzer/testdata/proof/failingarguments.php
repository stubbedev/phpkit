<?php

declare(strict_types=1);

namespace Proof\FailingArguments;

final class Go
{
    public function go(): int
    {
        return 1;
    }
}

function ran(?Go $go): int
{
    return $go->go();
}

function halved(int|string $number): int
{
    return intdiv($number, 2);
}

function checked(?Go $go): int
{
    return $go === null ? 0 : $go->go();
}

function calls(): int
{
    return ran(null) + ran(new Go()) + halved('4') + halved(4) + checked(null);
}
