<?php

namespace App\Controller;

use Symfony\Component\Routing\Attribute\Route;

abstract class Base
{
    #[Route('/base', name: 'base')]
    public function base(): void {}
}
