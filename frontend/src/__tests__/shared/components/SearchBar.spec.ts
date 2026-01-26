import { describe, it, expect, beforeEach } from 'vitest';
import { mount } from '@vue/test-utils';
import type { DOMWrapper, VueWrapper } from '@vue/test-utils';
import SearchBar from '@/shared/components/SearchBar.vue';

describe('SearchBar', () => {
  let wrapper: VueWrapper;
  let input: DOMWrapper<HTMLInputElement>;

  beforeEach(() => {
    wrapper = mount(SearchBar);
    input = wrapper.find('input');
  });

  it('emits search event on enter key with trimmed value when input is not empty', async () => {
    await input.setValue('  AAPL  ');
    await input.trigger('keyup.enter');

    expect(wrapper.emitted()).toHaveProperty('search');
    expect(wrapper.emitted('search')).toHaveLength(1);
    expect(wrapper.emitted('search')![0]).toEqual(['AAPL']);
  });

  it('does not emit search event on enter key when input is empty or only whitespace', async () => {
    await input.setValue('');
    await input.trigger('keyup.enter');

    await input.setValue('   ');
    await input.trigger('keyup.enter');

    expect(wrapper.emitted('search')).toBeFalsy();
  });

  it('emits search event with empty string on backspace when input becomes empty after having a value', async () => {
    await input.setValue('AAPL');
    await input.trigger('keyup.enter');

    await input.setValue('');
    await input.trigger('keyup.backspace');

    expect(wrapper.emitted()).toHaveProperty('search');
    expect(wrapper.emitted('search')).toHaveLength(2);
    expect(wrapper.emitted('search')![1]).toEqual(['']);
  });

  it('does not emit search event on backspace when input is not empty', async () => {
    await input.setValue('GOOGL');
    await input.trigger('keyup.backspace');

    expect(wrapper.emitted('search')).toBeUndefined();
  });

  it('does not emit search event on backspace when hadValue is false', async () => {
    await input.setValue('');
    await input.trigger('keyup.backspace');

    expect(wrapper.emitted('search')).toBeFalsy();
  });

  it('emits search event on backspace only once after clearing, even with multiple backspaces', async () => {
    await input.setValue('AAPL');
    await input.trigger('keyup.enter');

    await input.setValue('');
    await input.trigger('keyup.backspace');
    await input.trigger('keyup.backspace');

    expect(wrapper.emitted()).toHaveProperty('search');
    expect(wrapper.emitted('search')).toHaveLength(2);
    expect(wrapper.emitted('search')![1]).toEqual(['']);
  });
});