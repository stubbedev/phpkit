<?php

namespace Symfony\Component\DependencyInjection\Loader\Configurator;

use App\Service\Reports;

return static function (ContainerConfigurator $container): void {
    $container->services()
        ->set('reports.other', Reports::class)
        ->factory([Reports::class, 'create'])
        ->call('setLogger', [])
        ->tag('kernel.event_listener', ['event' => 'order.refunded', 'method' => 'onPaid']);
};
