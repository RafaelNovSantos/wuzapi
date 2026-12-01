<script>
  export let preview;
</script>

{#snippet cardContent()}
  {#if preview.thumbnail}
    <img
      class="link-preview-thumb"
      src={preview.thumbnail}
      alt={preview.title || 'Vista previa del enlace'}
      loading="lazy"
    />
  {/if}
  {#if preview.title || preview.description || preview.domain}
    <div class="link-preview-body">
      {#if preview.title}
        <strong class="link-preview-title">{preview.title}</strong>
      {/if}
      {#if preview.description}
        <span class="link-preview-desc">{preview.description}</span>
      {/if}
      {#if preview.domain}
        <small class="link-preview-domain">{preview.domain}</small>
      {/if}
    </div>
  {/if}
{/snippet}

{#if preview.url}
  <a
    class="link-preview"
    href={preview.url}
    target="_blank"
    rel="noopener noreferrer"
  >
    {@render cardContent()}
  </a>
{:else}
  <div class="link-preview">
    {@render cardContent()}
  </div>
{/if}
