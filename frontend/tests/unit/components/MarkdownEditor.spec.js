import {mount} from '@vue/test-utils';

import MarkdownEditor from '@/components/MarkdownEditor.vue';
import {uploadMedia} from '@/controllers/Media';

jest.mock('@/controllers/Media', () => ({
  uploadMedia: jest.fn(),
}));

function mountEditor(content = '') {
  return mount({
    components: {MarkdownEditor},
    data() {
      return {content};
    },
    template: '<MarkdownEditor v-model="content" />',
  });
}

function dispatchDragEvent(element, type, dataTransfer) {
  const event = new Event(type, {bubbles: true, cancelable: true});
  Object.defineProperty(event, 'dataTransfer', {value: dataTransfer});
  element.dispatchEvent(event);
  return event;
}

function flushPromises() {
  return new Promise((resolve) => setTimeout(resolve, 0));
}

beforeEach(() => {
  uploadMedia.mockReset();
});

test('uploads an image dropped on the editor', async () => {
  uploadMedia.mockResolvedValue('https://example.com/photo.png');
  const wrapper = mountEditor('Before ');
  const textarea = wrapper.find('textarea');
  textarea.element.setSelectionRange(
    textarea.element.value.length,
    textarea.element.value.length
  );
  const image = new File(['image-bytes'], 'photo.png', {type: 'image/png'});

  const event = dispatchDragEvent(textarea.element, 'drop', {
    files: [image],
    types: ['Files'],
  });

  expect(event.defaultPrevented).toBe(true);
  expect(uploadMedia).toHaveBeenCalledTimes(1);
  expect(uploadMedia).toHaveBeenCalledWith(image);
  expect(textarea.element.value).toBe('Before [image](uploading...)');

  await flushPromises();
  await wrapper.vm.$nextTick();

  expect(textarea.element.value).toBe(
    'Before [image](https://example.com/photo.png)'
  );
});

test('uses selected text as the alt text for a dropped image', async () => {
  uploadMedia.mockResolvedValue('https://example.com/photo.png');
  const wrapper = mountEditor('my photo');
  const textarea = wrapper.find('textarea');
  textarea.element.setSelectionRange(0, 2);
  const image = new File(['image-bytes'], 'photo.png', {type: 'image/png'});

  dispatchDragEvent(textarea.element, 'drop', {
    files: [image],
    types: ['Files'],
  });

  expect(textarea.element.value).toBe('[my](uploading...) photo');

  await flushPromises();
  await wrapper.vm.$nextTick();

  expect(textarea.element.value).toBe(
    '[my](https://example.com/photo.png) photo'
  );
});

test('inserts an error message when a dropped image upload fails', async () => {
  uploadMedia.mockRejectedValue('Media upload failed: invalid media format');
  const wrapper = mountEditor('');
  const textarea = wrapper.find('textarea');
  const image = new File(['image-bytes'], 'photo.png', {type: 'image/png'});

  dispatchDragEvent(textarea.element, 'drop', {
    files: [image],
    types: ['Files'],
  });

  await flushPromises();
  await wrapper.vm.$nextTick();

  expect(textarea.element.value).toBe(
    '[image](upload failed: Media upload failed: invalid media format)'
  );
});

test('ignores dropped files that are not images', async () => {
  const wrapper = mountEditor('Draft');
  const textarea = wrapper.find('textarea');
  const video = new File(['video-bytes'], 'clip.mp4', {type: 'video/mp4'});
  const text = new File(['notes'], 'notes.txt', {type: 'text/plain'});

  const event = dispatchDragEvent(textarea.element, 'drop', {
    files: [video, text],
    types: ['Files'],
  });

  expect(event.defaultPrevented).toBe(true);
  expect(uploadMedia).not.toHaveBeenCalled();
  expect(textarea.element.value).toBe('Draft');
});

test('only prevents default drag behavior for file drags', async () => {
  const wrapper = mountEditor('');
  const textarea = wrapper.find('textarea');

  const textDragOver = dispatchDragEvent(textarea.element, 'dragover', {
    files: [],
    types: ['text/plain'],
  });
  expect(textDragOver.defaultPrevented).toBe(false);

  const fileDragOver = dispatchDragEvent(textarea.element, 'dragover', {
    files: [],
    types: ['Files'],
  });
  expect(fileDragOver.defaultPrevented).toBe(true);

  const textDrop = dispatchDragEvent(textarea.element, 'drop', {
    files: [],
    types: ['text/plain'],
  });
  expect(textDrop.defaultPrevented).toBe(false);
});

test('still uploads a pasted image using the same flow', async () => {
  uploadMedia.mockResolvedValue('https://example.com/pasted.png');
  const wrapper = mountEditor('');
  const textarea = wrapper.find('textarea');
  const image = new File(['image-bytes'], 'pasted.png', {type: 'image/png'});
  const event = new Event('paste', {bubbles: true, cancelable: true});
  Object.defineProperty(event, 'clipboardData', {
    value: {
      items: [{type: 'image/png', getAsFile: () => image}],
    },
  });

  textarea.element.dispatchEvent(event);

  expect(uploadMedia).toHaveBeenCalledTimes(1);
  expect(uploadMedia).toHaveBeenCalledWith(image);
  expect(textarea.element.value).toBe('[image](uploading...)');

  await flushPromises();
  await wrapper.vm.$nextTick();

  expect(textarea.element.value).toBe(
    '[image](https://example.com/pasted.png)'
  );
});
