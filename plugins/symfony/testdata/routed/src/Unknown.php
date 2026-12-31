<?php

namespace Store;

use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;

class Unknown extends AbstractController
{
    public const GONE = 'gone';

    public function routes(): void
    {
        $this->generateUrl('hme');
        $this->generateUrl('users');
        $this->generateUrl('admin_logs');
        $this->generateUrl('product');
        $this->generateUrl('admin_greeting.fr');
        $this->generateUrl('blog_edit');
        $this->redirectToRoute(self::GONE);
    }
}
