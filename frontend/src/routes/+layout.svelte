<script lang="ts">
	import "modern-normalize/modern-normalize.css"
	import "../css/variables.css"
	import "../css/fonts.css"
	import "../css/base.css"
	import "../css/components.css"

	const {children} = $props()
</script>

{@render children?.()}
