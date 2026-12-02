<script lang="ts">
	// A finger-drawn signature. The picture is saved on a solid background, so it reads the same on the desk's screen.
	type Pad = { clear: () => void; png: () => string };
	let { label, ink = $bindable(false), pad = $bindable() }: { label: string; ink?: boolean; pad?: Pad } = $props();

	let canvas = $state() as HTMLCanvasElement;
	let last: [number, number] | null = null;
	const ctx = () => canvas.getContext('2d')!;
	const at = (e: PointerEvent): [number, number] => {
		const r = canvas.getBoundingClientRect();
		const k = canvas.width / (r.width || canvas.width);
		return [((e.clientX ?? 0) - r.left) * k, ((e.clientY ?? 0) - r.top) * k];
	};

	function down(e: PointerEvent) {
		last = at(e);
		canvas.setPointerCapture?.(e.pointerId);
		const c = ctx();
		c.strokeStyle = getComputedStyle(canvas).color;
		c.lineWidth = 5;
		c.lineCap = 'round';
		c.lineJoin = 'round';
		ink = true;
	}
	function move(e: PointerEvent) {
		if (!last) return;
		const p = at(e);
		const c = ctx();
		c.beginPath();
		c.moveTo(...last);
		c.lineTo(...p);
		c.stroke();
		last = p;
	}
	pad = {
		clear() {
			ctx().clearRect(0, 0, canvas.width, canvas.height);
			ink = false;
		},
		png() {
			const out = document.createElement('canvas');
			[out.width, out.height] = [canvas.width, canvas.height];
			const c = out.getContext('2d')!;
			c.fillStyle = getComputedStyle(canvas).backgroundColor;
			c.fillRect(0, 0, out.width, out.height);
			c.drawImage(canvas, 0, 0);
			return out.toDataURL('image/png');
		}
	};
</script>

<canvas bind:this={canvas} data-part="pad" width="1200" height="360" aria-label={label} onpointerdown={down} onpointermove={move} onpointerup={() => (last = null)} onpointercancel={() => (last = null)}></canvas>
