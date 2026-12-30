<?php

namespace Vendor\Shop\Controller;

use Magento\Framework\App\ActionInterface;
use Vendor\Shop\Model\Orders;

class Save implements ActionInterface
{
    public function __construct(private Orders $orders)
    {
    }

    public function execute()
    {
        return $this->orders->save(1);
    }
}
