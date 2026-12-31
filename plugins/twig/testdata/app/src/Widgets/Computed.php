<?php

namespace App\Widgets;

use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;
use Symfony\UX\TwigComponent\Attribute\FromMethod;

#[AsTwigComponent('computed', new FromMethod('template'))]
final class Computed
{
    public function template(): string
    {
        return $this->other();
    }

    private function other(): string {}
}
