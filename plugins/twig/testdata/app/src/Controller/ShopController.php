<?php

namespace App\Controller;

use App\Order;
use Twig\Environment;

class ShopController
{
    public function __construct(private Environment $twig)
    {
    }

    public function show(Order $order): string
    {
        return $this->twig->render('shop/show.html.twig', ['order' => $order, 'names' => ['a' => 'Ann', 'b' => 'Bo'], 'user' => 'Ann']);
    }

    public function mail(Order $order): string
    {
        return $this->twig->render('@mail/shipped.html.twig', ['order' => $order]);
    }

    public function panel(): void
    {
        $this->twig->display('@Tools/panel.html.twig', ['tool' => 'saw']);
        $this->twig->load('@AcmeBlog/post.html.twig');
    }

    public function given(array $all): string
    {
        return $this->twig->render('shop/shadowed.html.twig', ['always' => $all['always']]) . $this->twig->render('shop/shadowed.html.twig', ['staging' => 'text']);
    }
}
