<?php

namespace App\Widgets;

use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;
use Symfony\UX\TwigComponent\Attribute\FromMethod;

#[AsTwigComponent('named', new FromMethod('template'))]
final class Named
{
    public function template(): string {}
}
