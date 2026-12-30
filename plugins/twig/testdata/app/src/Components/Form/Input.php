<?php

namespace App\Components\Form;

use App\Order;
use Symfony\UX\TwigComponent\Attribute\AsTwigComponent;

#[AsTwigComponent(template: 'parts/input.html.twig', exposePublicProps: false, attributesVar: 'given')]
final class Input
{
    public ?Order $order = null;
}
