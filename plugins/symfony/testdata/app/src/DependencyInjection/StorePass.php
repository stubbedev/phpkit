<?php
namespace App\DependencyInjection;

use App\Service\Clock;
use App\Service\Mailer;
use Symfony\Component\DependencyInjection\ContainerBuilder;
use Symfony\Component\DependencyInjection\Definition;

class StorePass
{
    private const CACHED = 'cached.';

    /** @param list<string> $names */
    public function process(ContainerBuilder $container, array $names, string $class): void
    {
        foreach ($names as $name) {
            $id = $name . '.store';
            try {
                $store = $container->getDefinition($id);
            } catch (\Exception) {
                $store = new Definition(Mailer::class, []);
                $container->setDefinition($id, $store);
            }
            $container->register(self::CACHED . $name . '.store', Clock::class)->setPublic(true);
            $container->setDefinition($name . '.open', new Definition($class));
            $container->setDefinition($name . '.open', new Definition(Clock::class));
            $container->setDefinition($name, new Definition(Clock::class));
            $container->register(sprintf('%s.queue.%s', $name, $class), Clock::class);
        }
        $container->register('store.clock', Clock::class);
        $container->register('app.mailer', Clock::class);
        $container->register('store.torn', Clock::class);
        $container->register('store.torn', Mailer::class);
        $container->register('store.given', $class);
    }
}

function stored(ContainerBuilder $container): void
{
    $one = $container->get('product.store');
    $cached = $container->get('cached.product.store');
    $open = $container->get('product.open');
    $unknown = $container->get('product');
    $clock = $container->get('store.clock');
    $mailer = $container->get('app.mailer');
    $queue = $container->get('product.queue.mails');
    $torn = $container->get('store.torn');
    $given = $container->get('store.given');
}
