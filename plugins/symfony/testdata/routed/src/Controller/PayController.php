<?php

namespace Store\Controller;

use Store\RouteName;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\Routing\Attribute\Route;

class PayController extends AbstractController
{
    #[Route('/pay', name: RouteName::Pay->value)]
    public function pay(): void {}

    #[Route('/receipt', name: RouteName::RECEIPT)]
    public function receipt(): void {}
}
