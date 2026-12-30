<?php

namespace App\Controller;

use Symfony\Component\Routing\Attribute\Route;

#[Route('/plain')]
class Plain
{
    public function __invoke(): void {}
}
