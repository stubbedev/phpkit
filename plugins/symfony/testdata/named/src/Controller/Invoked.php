<?php

namespace App\Controller;

use Symfony\Component\Routing\Attribute\Route;

#[Route('/invoked', name: 'app_invoked')]
class Invoked
{
    public function __invoke(): void {}
}
