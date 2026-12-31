<?php

namespace Symfony\Bundle\FrameworkBundle\Controller;

abstract class AbstractController
{
    protected function getParameter(string $name): mixed {}

    protected function generateUrl(string $route, array $parameters = []): string {}

    protected function redirectToRoute(string $route, array $parameters = [], int $status = 302): object {}

    protected function render(string $view, array $parameters = []): object {}
}
