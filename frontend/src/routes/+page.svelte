<script lang="ts">
	import Task from './_components/Task.svelte';
	import { FetchPureTask, MarkComplete } from '../../wailsjs/go/main/App';
	import { onMount } from 'svelte';
	import codeAsset from '$lib/assets/code_asset.png';
	import dsaAsset from '$lib/assets/dsa_asset.png';
	import lectureAsset from '$lib/assets/lecture_asset.png';
	import gymAsset from '$lib/assets/gym_asset.png';

	let taskNames = ['gym', 'lecture', 'dsa', 'code'];
	let tasks: Record<string, any> = {};

	onMount(async () => {
		const fetchedTasks: Record<string, any> = {};
		for (const name of taskNames) {
			try {
				const data = await FetchPureTask(name);
				fetchedTasks[name] = data;
			} catch (e) {
				console.error(`Failed to fetch task: ${name}`, e);
			}
		}
		tasks = fetchedTasks;
	});

	async function onComplete(taskName: string) {
		await MarkComplete(taskName); // let backend validate

		try {
			const updatedData = await FetchPureTask(taskName);
			tasks = {
				...tasks,
				[taskName]: updatedData
			};
		} catch (e) {
			console.error(`Failed to refetch task: ${taskName}`, e);
		}
	}
</script>

{#if Object.keys(tasks).length !== 0}
	<div class="parent bg-[#171717]">
		<div class="div1">
			<Task
				bgColor="#fcb75d"
				textColor="#333333"
				task_title={'gym'}
				current_streak={tasks['gym'].CurStreak}
				max_streak={tasks['gym'].MaxStreak}
				showButton={tasks['gym'].IsComplete}
				onComplete={() => onComplete('gym')}
				imgUrl={gymAsset}
			/>
		</div>
		<div class="div2">
			<Task
				textColor="#fcb75d"
				bgColor="#333333"
				task_title={'dsa'}
				current_streak={tasks['dsa'].CurStreak}
				max_streak={tasks['dsa'].MaxStreak}
				showButton={tasks['dsa'].IsComplete}
				onComplete={() => onComplete('dsa')}
				imgUrl={dsaAsset}
			/>
		</div>
		<div class="div3">
			<Task
				textColor="#fcb75d"
				bgColor="#333333"
				task_title={'lecl'}
				current_streak={tasks['lecture'].CurStreak}
				max_streak={tasks['lecture'].MaxStreak}
				showButton={tasks['lecture'].IsComplete}
				onComplete={() => onComplete('lecture')}
				imgUrl={lectureAsset}
			/>
		</div>
		<div class="div4">
			<Task
				bgColor="#fcb75d"
				textColor="#333333"
				task_title={'code'}
				current_streak={tasks['code'].CurStreak}
				max_streak={tasks['code'].MaxStreak}
				showButton={tasks['code'].IsComplete}
				onComplete={() => onComplete('code')}
				imgUrl={codeAsset}
			/>
		</div>
	</div>
{/if}
