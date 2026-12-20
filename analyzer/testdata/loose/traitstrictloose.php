<?php

namespace TraitStrict;

trait LooseTrait
{
    public function loose(Label $label): int
    {
        return strlen($label);
    }
}

class LooseUser
{
    use StrictTrait;
}
