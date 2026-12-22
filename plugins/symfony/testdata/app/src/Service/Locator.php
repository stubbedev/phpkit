<?php
namespace App\Service;

use Symfony\Component\DependencyInjection\ContainerInterface;

final class Locator
{
    public function lookups(ContainerInterface $container): void
    {
        $public = $container->get('app.mailer');
        $private = $container->get('app.clock');
        $unknown = $container->get('app.unknown');
        if ($container->has('app.optional')) {
            $guarded = $container->get('app.optional');
        }
        $hasPrivate = $container->has('app.clock');
    }
}
