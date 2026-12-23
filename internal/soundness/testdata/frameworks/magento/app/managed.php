<?php

namespace App;

use Magento\Framework\App\ObjectManager;

function managed(): void
{
    $manager = ObjectManager::getInstance();
    $stock = $manager->get(StockInterface::class);
    $thing = $manager->create(Thing::class);
    $shared = $manager->get('App\Thing');
    $results = $manager->create(StockSearchResultsInterface::class);
    $items = $results->getItems();
    $counted = $results->setTotalCount(4)->getTotalCount();
    $total = $results->getTotalCount();
}

function generated(): void
{
    $manager = ObjectManager::getInstance();
    $factory = $manager->get(ThingFactory::class);
    $thing = $factory->create();
    $filled = $factory->create(['data' => ['colour' => 'red']]);
    $stockFactory = $manager->get(StockInterfaceFactory::class);
    $stock = $stockFactory->create();
    $proxy = $manager->create(Thing\Proxy::class);
    $label = $proxy->getLabel();
    $intercepted = $manager->create(Stock\Interceptor::class);
    $quantity = $intercepted->getQuantity();
}

function extensions(): void
{
    $extension = ObjectManager::getInstance()->create(StockExtension::class);
    $made = ObjectManager::getInstance()->get(StockExtensionFactory::class)->create();
    $empty = $extension->getWarehouseCode();
    $set = $extension->setWarehouseCode('a');
    $code = $extension->getWarehouseCode();
    $tags = $extension->setTags(['x'])->getTags();
    $featured = $extension->setIsFeatured(true)->getIsFeatured();
    $stock = (new Stock())->extend($extension);
    $related = $extension->setRelated($stock)->getRelated();
    $attributes = $stock->getExtensionAttributes();
    $warehouse = $attributes?->getWarehouseCode();
}
