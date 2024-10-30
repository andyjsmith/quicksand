export type Template = {
	id: number
	enabled: boolean
	name: string
	description: string
	software: string[]
	icon: string
	color: string
	created_at: string
	created_by: number
}

export type TemplateAdmin = {
	id: number
	enabled: boolean
	name: string
	description: string
	software: string[]
	icon: string
	color: string
	vmid: number
	iface: string
	username: string
	password: string
	created_at: string
	created_by: number
}
export type Deployment = {
	id: number
	user_id: number
	template_id: number
	successful: boolean
	completed: boolean
	created_at: string
	status: string
	template_name: string
	template_icon: string
	template_color: string
}

export type Error = {
	error: string
}

export type ProxmoxInterface = {
	iface: string
	type: string
	active: boolean
	comments: string
	ipv4: string
	ipv6: string
}

export type CustomNetwork = {
	id: string
	name: string
	enabled: boolean
}

export type Networks = {
	internet: boolean
	isolated: boolean
	warp: boolean
	custom: CustomNetwork[]
}

export type EventInfo = {
	id: number
	timestamp: string
	type: number
	type_string: string
	user_id: number
	username: string
	message: string
}