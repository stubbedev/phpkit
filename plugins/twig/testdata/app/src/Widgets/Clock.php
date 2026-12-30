<?php

namespace App\Widgets;

use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;

#[AsTwigComponent]
final class Clock
{
    public int $zone = 0;
}
