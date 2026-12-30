<?php

namespace Drupal\shop;

use Drupal\Core\Extension\ModuleHandlerInterface;
use Drupal\Core\Hook\Attribute\Hook;

final class Prices {

  public function __construct(private ModuleHandlerInterface $modules) {}

  public function setLogger(object $logger): void {}

  public function page(string $product): array {
    $prices = [];
    $this->modules->alter('prices', $prices);
    $this->modules->invokeAll('shop_shown');
    return $prices;
  }

  public function title(): string {
    return '';
  }

  public function access(): bool {
    return TRUE;
  }

  public function permissions(): array {
    return [];
  }

  #[Hook('shop_shown')]
  public function shown(): void {}

  public function never(): void {}

}
