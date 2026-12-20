<?php

declare(strict_types=1);

namespace TraitStrict;

trait StrictTrait
{
    public function strict(Label $label): int
    {
        return strlen($label);
    }
}

class Label
{
    public function __toString(): string
    {
        return 'label';
    }
}

class StrictUser
{
    use LooseTrait;
}
