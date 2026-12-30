<?php

namespace Magento\Framework\App { interface ActionInterface { public function execute(); } }
namespace Magento\Framework\Event { interface ManagerInterface { public function dispatch($eventName, array $data = []); } interface ObserverInterface { public function execute($observer); } }
