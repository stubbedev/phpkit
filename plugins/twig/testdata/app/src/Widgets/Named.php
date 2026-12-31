<?php

namespace App\Widgets;

use App\Order;
use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;
use Symfony\UX\TwigComponent\Attribute\FromMethod;

#[AsTwigComponent('named', new FromMethod('template'))]
final class Named
{
    public Order $order;

    public function template(): string
    {
        if ($this->order->number) {
            return 'parts/named.html.twig';
        }

        return 'parts/numbered.html.twig';
    }
}
