<?php

namespace Store;

use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\DependencyInjection\Attribute\Autowire;
use Symfony\Component\DependencyInjection\ContainerInterface;

class Known extends AbstractController
{
    public function __construct(
        #[Autowire('@shop.stock')] private object $stock,
        #[Autowire('%store.currency%/%env(HOME)%/%shop.unit%')] private string $text,
        #[Autowire(service: 'store.basket')] private object $basket,
    ) {}

    public function routes(string $name): void
    {
        $this->generateUrl('home');
        $this->generateUrl('contact');
        $this->generateUrl('start');
        $this->generateUrl('blog_show');
        $this->generateUrl('admin_users');
        $this->generateUrl('admin_deep_logs');
        $this->generateUrl('array_logs');
        $this->generateUrl('admin_listed_two');
        $this->generateUrl('admin_greeting.da');
        $this->generateUrl('_debug');
        $this->generateUrl('shop_product');
        $this->generateUrl('made_anything');
        $this->generateUrl('orders_remove');
        $this->generateUrl(RouteName::RECEIPT);
        $this->generateUrl(RouteName::Pay->value);
        $this->generateUrl($name);
    }

    public function services(ContainerInterface $container): void
    {
        $container->get('store.cart');
        $container->get('store.default_cart');
        $container->get('store.log');
        $container->getParameter('store.limit');
        $container->getParameter('store.debug');
    }
}
