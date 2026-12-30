<?php

namespace App\Controller\ShopBundle;

use Symfony\Component\Routing\Attribute\Route;

#[Route('/cart')]
class CartController
{
    public function __invoke(): void {}

    #[Route('/add', methods: ['POST'])]
    public function add_action(): void {}
}
