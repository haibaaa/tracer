<script lang="ts">
	import Button from '$lib/components/ui/button/button.svelte';
	import * as Card from '$lib/components/ui/card/index.js';
	export let task_title: string;
	export let current_streak: number;
	export let max_streak: number;
	export let showButton: boolean;
	export let imgUrl: string;
	export let textColor: string;
	export let bgColor: string;
	export let onComplete: () => void;

	function handleClick() {
		onComplete();
		showButton = false;
	}
</script>

<Card.Root
	class="flex h-full w-full p-0 font-mono select-none"
	style="background-color: {bgColor}; color: {textColor}"
>
	<div class="m-0 p-0">
		<img
			src={imgUrl}
			alt="Placeholder"
			class="h-54 w-full rounded-t-xl bg-[#333333] object-cover"
		/>
	</div>
	<Card.Header>
		<div class="flex w-full items-center justify-between text-2xl">
			<span class="text-3xl">{task_title}</span>

			<!-- group current + max streaks to right -->
			<div class="flex items-center gap-4">
				<span>[{current_streak}]</span>
				<span>MAX: [{max_streak}]</span>
			</div>
		</div>
		{#if showButton}
			<Button onclick={() => handleClick()}>COMPLETE</Button>
		{:else}
			<Button disabled={true}>COMPLETED</Button>
		{/if}
	</Card.Header>
</Card.Root>
