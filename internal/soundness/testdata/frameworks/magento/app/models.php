<?php

namespace App;

use Magento\Framework\Api\ExtensibleDataInterface;
use Magento\Framework\Api\SearchResultsInterface;
use Magento\Framework\DataObject;

interface StockInterface extends ExtensibleDataInterface
{
    /** @return \App\StockExtensionInterface|null */
    public function getExtensionAttributes();

    public function getQuantity(): int;
}

interface StockSearchResultsInterface extends SearchResultsInterface
{
    /** @return \App\StockInterface[] */
    public function getItems();
}

class Stock implements StockInterface
{
    private ?StockExtensionInterface $extension = null;

    public function getExtensionAttributes()
    {
        return $this->extension;
    }

    public function extend(StockExtensionInterface $extension): static
    {
        $this->extension = $extension;

        return $this;
    }

    public function getQuantity(): int
    {
        return 3;
    }
}

class Thing extends DataObject
{
    public function getLabel(): string
    {
        return 'thing';
    }
}

class BetterThing extends Thing
{
}
