<?php

namespace Drupal\shop;

use Drupal\Core\Form\FormInterface;

final class SettingsForm implements FormInterface {

  public function buildForm(array $form, $form_state) {
    $form['reset'] = ['#submit' => ['::reset']];
    return $form;
  }

  public function submitForm(array &$form, $form_state) {}

  public function reset(): void {}

}
