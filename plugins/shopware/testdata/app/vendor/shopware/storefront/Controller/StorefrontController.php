<?php

namespace Shopware\Storefront\Controller;

abstract class StorefrontController
{
    protected function renderStorefront(string $view, array $parameters = []): object {}
}
