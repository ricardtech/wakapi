PetiteVue.createApp({
    $delimiters: ['${', '}'],
    activityChartSvg: '',
    get currentInterval() {
        const urlParams = new URLSearchParams(window.location.search)
        if (urlParams.has('interval')) return urlParams.get('interval')
        if (!urlParams.has('from') && !urlParams.has('to')) return 'today'
        return null
    },
    mounted({userId}) {
        const srcParams = new URLSearchParams(window.location.search)
        const chartParams = new URLSearchParams({
            dark: '',
            noattr: '',
            lang: 'pt-br',
            nocache: '1',
        })
        for (const key of ['project', 'language', 'machine', 'label', 'category']) {
            if (srcParams.has(key)) chartParams.set(key, srcParams.get(key))
        }
        fetch(`api/activity/chart/${userId}.svg?${chartParams.toString()}`, { cache: 'no-cache' })
            .then(res => res.text())
            .then(data => this.activityChartSvg = data)
    }
}).mount('#summary-page')
