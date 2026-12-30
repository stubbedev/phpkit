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
}
