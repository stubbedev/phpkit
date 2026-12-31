<?php

namespace App\Widgets;

use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;

#[AsTwigComponent]
final class Clock
{
    public int $zone = 0;

    public function mount(string $city = '', int $zone = 0): void
    {
        $this->zone = $city === '' ? $zone : 1;
    }
}
