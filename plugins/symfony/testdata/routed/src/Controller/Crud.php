<?php

namespace Store\Controller;

use Symfony\Component\Routing\Attribute\Route;

abstract class Crud
{
    #[Route('/remove', name: '_remove')]
    public function remove(): void {}
}
