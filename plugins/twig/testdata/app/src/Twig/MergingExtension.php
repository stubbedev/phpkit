<?php

namespace App\Twig;

use App\Order;
use Twig\Extension\AbstractExtension;
use Twig\Extension\GlobalsInterface;

class MergingExtension extends AbstractExtension implements GlobalsInterface
{
    public function getGlobals(): array
    {
        if (rand(0, 1)) {
            return more();
        }

        return ['merged' => new Order()];
    }
}
