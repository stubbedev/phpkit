<?php

namespace StandIns;

class Base
{
    public function described(): string
    {
        return 'base';
    }
}

class OtherBase
{
    public function described(): int
    {
        return 1;
    }
}

function taken(Base $of): void
{
}

function takenBack(callable $back): string
{
    return $back();
}
