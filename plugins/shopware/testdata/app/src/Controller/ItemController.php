<?php

namespace App\Controller;

use App\Item;
use Shopware\Storefront\Controller\StorefrontController;

class ItemController extends StorefrontController
{
    public function show(Item $item): object
    {
        return $this->renderStorefront('page.html.twig', ['item' => $item]);
    }

    public function kinds(Item $item): object
    {
        return $this->renderStorefront('kinds.html.twig', ['item' => $item]);
    }
}
